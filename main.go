package main

import (
	"encoding/base64"
	"fmt"
	"io/ioutil"
	"math/rand"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"gopkg.in/yaml.v3"
)

//
// --------------------------
// Docker Compose structs
// --------------------------
type ComposeFile struct {
	Version  string                    `yaml:"version"`
	Services map[string]ComposeService `yaml:"services"`
	Volumes  map[string]interface{}    `yaml:"volumes,omitempty"`
	Secrets  map[string]interface{}    `yaml:"secrets,omitempty"`
	Configs  map[string]interface{}    `yaml:"configs,omitempty"`
}

type ComposeService struct {
	Image       string      `yaml:"image"`
	Ports       []string    `yaml:"ports,omitempty"`
	Environment interface{} `yaml:"environment,omitempty"`
	Volumes     []string    `yaml:"volumes,omitempty"`
	Secrets     []string    `yaml:"secrets,omitempty"`
	Configs     []string    `yaml:"configs,omitempty"`
}

//
// --------------------------
// Kubernetes structs
// --------------------------
type K8sDeployment struct {
	APIVersion string            `yaml:"apiVersion"`
	Kind       string            `yaml:"kind"`
	Metadata   map[string]string `yaml:"metadata"`
	Spec       DeploymentSpec    `yaml:"spec"`
}

type DeploymentSpec struct {
	Replicas int             `yaml:"replicas"`
	Selector SelectorSpec    `yaml:"selector"`
	Template PodTemplateSpec `yaml:"template"`
}

type SelectorSpec struct {
	MatchLabels map[string]string `yaml:"matchLabels"`
}

type PodTemplateSpec struct {
	Metadata map[string]map[string]string `yaml:"metadata"`
	Spec     PodSpec                      `yaml:"spec"`
}

type PodSpec struct {
	Containers    []ContainerSpec `yaml:"containers"`
	Volumes       []VolumeSpec    `yaml:"volumes,omitempty"`
	RestartPolicy string          `yaml:"restartPolicy,omitempty"`
}

type ContainerSpec struct {
	Name         string          `yaml:"name"`
	Image        string          `yaml:"image"`
	Ports        []ContainerPort `yaml:"ports,omitempty"`
	Env          []EnvVar        `yaml:"env,omitempty"`
	VolumeMounts []VolumeMount   `yaml:"volumeMounts,omitempty"`
	Resources    *ResourceLimits `yaml:"resources,omitempty"`
}

type ContainerPort struct {
	ContainerPort int `yaml:"containerPort"`
}

type EnvVar struct {
	Name  string `yaml:"name"`
	Value string `yaml:"value"`
}

type VolumeSpec struct {
	Name      string        `yaml:"name"`
	Secret    *SecretVolume `yaml:"secret,omitempty"`
	ConfigMap *ConfigVolume `yaml:"configMap,omitempty"`
}

type SecretVolume struct {
	SecretName string `yaml:"secretName"`
}

type ConfigVolume struct {
	Name string `yaml:"name"`
}

type VolumeMount struct {
	Name      string `yaml:"name"`
	MountPath string `yaml:"mountPath"`
	ReadOnly  bool   `yaml:"readOnly,omitempty"`
}

type ResourceLimits struct {
	Requests map[string]string `yaml:"requests,omitempty"`
	Limits   map[string]string `yaml:"limits,omitempty"`
}

type K8sService struct {
	APIVersion string            `yaml:"apiVersion"`
	Kind       string            `yaml:"kind"`
	Metadata   map[string]string `yaml:"metadata"`
	Spec       ServiceSpec       `yaml:"spec"`
}

type ServiceSpec struct {
	Selector map[string]string `yaml:"selector"`
	Ports    []ServicePort     `yaml:"ports"`
	Type     string            `yaml:"type,omitempty"`
}

type ServicePort struct {
	Port       int `yaml:"port"`
	TargetPort int `yaml:"targetPort"`
}

type K8sSecret struct {
	APIVersion string            `yaml:"apiVersion"`
	Kind       string            `yaml:"kind"`
	Metadata   map[string]string `yaml:"metadata"`
	Data       map[string]string `yaml:"data"`
	Type       string            `yaml:"type,omitempty"`
}

type K8sConfigMap struct {
	APIVersion string            `yaml:"apiVersion"`
	Kind       string            `yaml:"kind"`
	Metadata   map[string]string `yaml:"metadata"`
	Data       map[string]string `yaml:"data"`
}

//
// --------------------------
// Helpers (compose→k8s)
// --------------------------
func normalizeEnvironment(env interface{}) []EnvVar {
	var result []EnvVar
	switch v := env.(type) {
	case map[string]interface{}:
		for k, val := range v {
			result = append(result, EnvVar{Name: k, Value: fmt.Sprintf("%v", val)})
		}
	case []interface{}:
		for _, item := range v {
			if s, ok := item.(string); ok {
				parts := strings.SplitN(s, "=", 2)
				if len(parts) == 2 {
					result = append(result, EnvVar{Name: parts[0], Value: parts[1]})
				}
			}
		}
	}
	return result
}

func parsePort(port string) (servicePort, containerPort int) {
	parts := strings.Split(port, ":")
	switch len(parts) {
	case 1:
		containerPort, _ = strconv.Atoi(parts[0])
		servicePort = containerPort
	case 2:
		servicePort, _ = strconv.Atoi(parts[0])
		containerPort, _ = strconv.Atoi(parts[1])
	case 3:
		servicePort, _ = strconv.Atoi(parts[1])
		containerPort, _ = strconv.Atoi(parts[2])
	default:
		servicePort, containerPort = 0, 0
	}
	return
}

func sanitizeName(name string) string {
	re := regexp.MustCompile(`[^a-z0-9.-]+`)
	name = strings.ToLower(name)
	name = re.ReplaceAllString(name, "-")
	name = strings.Trim(name, "-.")
	return name
}

//
// --------------------------
// Kind / kubectl helpers
// --------------------------
func ensureKind() error {
	if _, err := exec.LookPath("kind"); err != nil {
		return fmt.Errorf("Kind is not installed. Please install Kind: https://kind.sigs.k8s.io/")
	}
	return nil
}

func createKindCluster(name string) error {
	cmd := exec.Command("kind", "create", "cluster", "--name", name)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func destroyKindCluster(name string) error {
	cmd := exec.Command("kind", "delete", "cluster", "--name", name)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func applyYAML(file string) error {
	cmd := exec.Command("kubectl", "apply", "-f", file)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func randomClusterName() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("compose2k8s-%d", rand.Intn(100000))
}

func getCurrentKindCluster() (string, error) {
	cmd := exec.Command("kubectl", "config", "current-context")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get current cluster: %w", err)
	}
	ctx := strings.TrimSpace(string(out))
	if !strings.HasPrefix(ctx, "kind-") {
		return "", fmt.Errorf("current context is not a kind cluster: %s", ctx)
	}
	return strings.TrimPrefix(ctx, "kind-"), nil
}

//
// --------------------------
// Transformation core
// --------------------------
func transformAndMaybeApply(compose ComposeFile, replicasOverride int, overrideImage string, apply bool) error {
	// Secrets
	for secretName, sData := range compose.Secrets {
		kName := sanitizeName(secretName)
		secret := K8sSecret{
			APIVersion: "v1",
			Kind:       "Secret",
			Metadata:   map[string]string{"name": kName},
			Data:       map[string]string{},
			Type:       "Opaque",
		}
		if sMap, ok := sData.(map[string]interface{}); ok {
			for k, v := range sMap {
				content := fmt.Sprintf("%v", v)
				secret.Data[k] = base64.StdEncoding.EncodeToString([]byte(content))
			}
		}
		out, _ := yaml.Marshal(&secret)
		file := fmt.Sprintf("%s-secret.yaml", kName)
		if err := ioutil.WriteFile(file, out, 0644); err != nil {
			return err
		}
		fmt.Println("Generated", file)
		if apply {
			if err := applyYAML(file); err != nil {
				return fmt.Errorf("failed to apply %s: %w", file, err)
			}
		}
	}

	// ConfigMaps
	for cfgName, cfgData := range compose.Configs {
		kName := sanitizeName(cfgName)
		config := K8sConfigMap{
			APIVersion: "v1",
			Kind:       "ConfigMap",
			Metadata:   map[string]string{"name": kName},
			Data:       map[string]string{},
		}
		if cMap, ok := cfgData.(map[string]interface{}); ok {
			for k, v := range cMap {
				config.Data[k] = fmt.Sprintf("%v", v)
			}
		}
		out, _ := yaml.Marshal(&config)
		file := fmt.Sprintf("%s-config.yaml", kName)
		if err := ioutil.WriteFile(file, out, 0644); err != nil {
			return err
		}
		fmt.Println("Generated", file)
		if apply {
			if err := applyYAML(file); err != nil {
				return fmt.Errorf("failed to apply %s: %w", file, err)
			}
		}
	}

	// Deployments + Services
	for name, service := range compose.Services {
		kName := sanitizeName(name)

		replicas := 1
		if replicasOverride > 0 {
			replicas = replicasOverride
		}
		img := service.Image
		if overrideImage != "" {
			img = overrideImage
		}

		dep := K8sDeployment{
			APIVersion: "apps/v1",
			Kind:       "Deployment",
			Metadata:   map[string]string{"name": kName},
			Spec: DeploymentSpec{
				Replicas: replicas,
				Selector: SelectorSpec{MatchLabels: map[string]string{"app": kName}},
				Template: PodTemplateSpec{
					Metadata: map[string]map[string]string{"labels": {"app": kName}},
					Spec: PodSpec{
						Containers: []ContainerSpec{
							{
								Name:  kName,
								Image: img,
								Ports: func() []ContainerPort {
									var ports []ContainerPort
									for _, p := range service.Ports {
										_, c := parsePort(p)
										if c > 0 {
											ports = append(ports, ContainerPort{ContainerPort: c})
										}
									}
									return ports
								}(),
								Env: normalizeEnvironment(service.Environment),
								VolumeMounts: func() []VolumeMount {
									var mounts []VolumeMount
									for _, sec := range service.Secrets {
										mounts = append(mounts, VolumeMount{
											Name:      sanitizeName(sec),
											MountPath: "/run/secrets/" + sanitizeName(sec),
											ReadOnly:  true,
										})
									}
									for _, cfg := range service.Configs {
										mounts = append(mounts, VolumeMount{
											Name:      sanitizeName(cfg),
											MountPath: "/etc/configs/" + sanitizeName(cfg),
											ReadOnly:  true,
										})
									}
									return mounts
								}(),
							},
						},
						Volumes: func() []VolumeSpec {
							var vols []VolumeSpec
							for _, sec := range service.Secrets {
								vols = append(vols, VolumeSpec{
									Name:   sanitizeName(sec),
									Secret: &SecretVolume{SecretName: sanitizeName(sec)},
								})
							}
							for _, cfg := range service.Configs {
								vols = append(vols, VolumeSpec{
									Name:      sanitizeName(cfg),
									ConfigMap: &ConfigVolume{Name: sanitizeName(cfg)},
								})
							}
							return vols
						}(),
					},
				},
			},
		}

		out, _ := yaml.Marshal(&dep)
		df := fmt.Sprintf("%s-deployment.yaml", kName)
		if err := ioutil.WriteFile(df, out, 0644); err != nil {
			return err
		}
		fmt.Println("Generated", df)
		if apply {
			if err := applyYAML(df); err != nil {
				return fmt.Errorf("failed to apply %s: %w", df, err)
			}
		}

		// Create Service if ports exist
		if len(service.Ports) > 0 {
			var svcPorts []ServicePort
			for _, p := range service.Ports {
				sp, cp := parsePort(p)
				if sp > 0 && cp > 0 {
					svcPorts = append(svcPorts, ServicePort{Port: sp, TargetPort: cp})
				}
			}
			svc := K8sService{
				APIVersion: "v1",
				Kind:       "Service",
				Metadata:   map[string]string{"name": kName},
				Spec: ServiceSpec{
					Selector: map[string]string{"app": kName},
					Ports:    svcPorts,
					Type:     "ClusterIP",
				},
			}
			out, _ := yaml.Marshal(&svc)
			sf := fmt.Sprintf("%s-service.yaml", kName)
			if err := ioutil.WriteFile(sf, out, 0644); err != nil {
				return err
			}
			fmt.Println("Generated", sf)
			if apply {
				if err := applyYAML(sf); err != nil {
					return fmt.Errorf("failed to apply %s: %w", sf, err)
				}
			}
		}
	}
	return nil
}

//
// --------------------------
// TUI with Huh
// --------------------------

var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1).
			Bold(true)

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#04B575")).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF0000")).
			Bold(true)

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00A1C9")).
			Bold(true)
)

func runTransformForm(apply bool) error {
	var (
		composePath string
		replicas    string
		imageOverride string
		clusterName string
	)

	// Pre-populate cluster name if we're in run mode and can detect current cluster
	if apply {
		if current, err := getCurrentKindCluster(); err == nil {
			clusterName = current
		} else {
			clusterName = randomClusterName()
		}
	}

	// Create form groups
	var groups []*huh.Group
	
	// Basic configuration group
	basicGroup := huh.NewGroup(
		huh.NewInput().
			Title("Docker Compose File Path").
			Description("Path to your docker-compose.yaml file").
			Value(&composePath).
			Placeholder("docker-compose.yaml").
			Validate(func(str string) error {
				if str == "" {
					return fmt.Errorf("compose file path is required")
				}
				if _, err := os.Stat(str); os.IsNotExist(err) {
					return fmt.Errorf("file does not exist: %s", str)
				}
				return nil
			}),

		huh.NewInput().
			Title("Replicas Override (Optional)").
			Description("Override replica count for all deployments").
			Value(&replicas).
			Placeholder("leave empty for default (1)").
			Validate(func(str string) error {
				if str == "" {
					return nil
				}
				if _, err := strconv.Atoi(str); err != nil {
					return fmt.Errorf("replicas must be a number")
				}
				return nil
			}),

		huh.NewInput().
			Title("Image Override (Optional)").
			Description("Override image for all containers").
			Value(&imageOverride).
			Placeholder("leave empty to use original images"),
	)
	groups = append(groups, basicGroup)

	// Add cluster name field only for apply mode
	if apply {
		clusterGroup := huh.NewGroup(
			huh.NewInput().
				Title("Kind Cluster Name").
				Description("Name for the Kind cluster").
				Value(&clusterName).
				Placeholder("auto-generated name").
				Validate(func(str string) error {
					if str == "" {
						return fmt.Errorf("cluster name is required")
					}
					return nil
				}),
		)
		groups = append(groups, clusterGroup)
	}

	// Create the form with all groups
	form := huh.NewForm(groups...)

	// Show the form with custom theme
	err := form.
		WithTheme(huh.ThemeCharm()).
		WithShowHelp(true).
		WithShowErrors(true).
		Run()

	if err != nil {
		return err
	}

	// Parse inputs
	replicasInt := 0
	if replicas != "" {
		replicasInt, _ = strconv.Atoi(replicas)
	}

	// Read and parse compose file
	fmt.Println(infoStyle.Render("📖 Reading Docker Compose file..."))
	data, err := ioutil.ReadFile(composePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	var compose ComposeFile
	if err := yaml.Unmarshal(data, &compose); err != nil {
		return fmt.Errorf("invalid YAML: %w", err)
	}

	fmt.Printf(infoStyle.Render("✅ Parsed compose file with %d services\n"), len(compose.Services))

	// Create cluster if in apply mode
	if apply {
		fmt.Printf(infoStyle.Render("🔧 Creating Kind cluster '%s'...\n"), clusterName)
		if err := createKindCluster(clusterName); err != nil {
			return fmt.Errorf("failed to create cluster: %w", err)
		}
		fmt.Println(successStyle.Render("✅ Cluster created successfully"))
	}

	// Transform and apply
	action := "Generating"
	if apply {
		action = "Generating and applying"
	}
	fmt.Printf(infoStyle.Render("⚙️  %s Kubernetes manifests...\n"), action)

	if err := transformAndMaybeApply(compose, replicasInt, imageOverride, apply); err != nil {
		return fmt.Errorf("transformation failed: %w", err)
	}

	if apply {
		fmt.Println(successStyle.Render("🚀 Application deployed successfully to Kubernetes!"))
		fmt.Printf(infoStyle.Render("💡 Use 'kubectl get pods' to check your deployments\n"))
	} else {
		fmt.Println(successStyle.Render("📄 Kubernetes manifests generated successfully!"))
		fmt.Printf(infoStyle.Render("💡 Use 'kubectl apply -f *.yaml' to deploy them\n"))
	}

	return nil
}

func runDestroyForm() error {
	var clusterName string

	// Try to get current cluster
	if current, err := getCurrentKindCluster(); err == nil {
		clusterName = current
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Kind Cluster Name").
				Description("Name of the Kind cluster to destroy").
				Value(&clusterName).
				Placeholder("current active cluster").
				Validate(func(str string) error {
					if str == "" {
						return fmt.Errorf("cluster name is required")
					}
					return nil
				}),
		),
	).
		WithTheme(huh.ThemeCharm()).
		WithShowHelp(true).
		WithShowErrors(true)

	if err := form.Run(); err != nil {
		return err
	}

	// Confirm destruction
	var confirm bool
	confirmForm := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(fmt.Sprintf("Destroy cluster '%s'?", clusterName)).
				Description("This action cannot be undone. All data in the cluster will be lost.").
				Value(&confirm),
		),
	).
		WithTheme(huh.ThemeCharm())

	if err := confirmForm.Run(); err != nil {
		return err
	}

	if !confirm {
		fmt.Println(infoStyle.Render("❌ Operation cancelled"))
		return nil
	}

	fmt.Printf(infoStyle.Render("🗑️  Destroying cluster '%s'...\n"), clusterName)
	if err := destroyKindCluster(clusterName); err != nil {
		return fmt.Errorf("failed to destroy cluster: %w", err)
	}

	fmt.Printf(successStyle.Render("💥 Cluster '%s' destroyed successfully\n"), clusterName)
	return nil
}

func main() {
	// Check if Kind is installed
	if err := ensureKind(); err != nil {
		fmt.Println(errorStyle.Render("❌ " + err.Error()))
		os.Exit(1)
	}

	for {
		fmt.Print("\033[H\033[2J") // Clear screen
		fmt.Println(titleStyle.Render("🍵 Docker Compose → Kubernetes Converter"))
		fmt.Println()

		var action string
		menuForm := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("What would you like to do?").
					Options(
						huh.NewOption("Transform Compose → K8s manifests", "transform"),
						huh.NewOption("Deploy Compose → K8s cluster", "deploy"),
						huh.NewOption("Destroy Kind cluster", "destroy"),
						huh.NewOption("Exit", "exit"),
					).
					Value(&action),
			),
		).
			WithTheme(huh.ThemeCharm()).
			WithShowHelp(true)

		err := menuForm.Run()
		if err != nil {
			fmt.Println(errorStyle.Render("❌ " + err.Error()))
			continue
		}

		switch action {
		case "transform":
			if err := runTransformForm(false); err != nil {
				fmt.Println(errorStyle.Render("❌ " + err.Error()))
				fmt.Println("\nPress Enter to continue...")
				fmt.Scanln()
				continue
			}
		case "deploy":
			if err := runTransformForm(true); err != nil {
				fmt.Println(errorStyle.Render("❌ " + err.Error()))
				fmt.Println("\nPress Enter to continue...")
				fmt.Scanln()
				continue
			}
		case "destroy":
			if err := runDestroyForm(); err != nil {
				fmt.Println(errorStyle.Render("❌ " + err.Error()))
				fmt.Println("\nPress Enter to continue...")
				fmt.Scanln()
				continue
			}
		case "exit":
			fmt.Println(successStyle.Render("👋 Goodbye!"))
			return
		}

		fmt.Println("\nPress Enter to return to main menu...")
		fmt.Scanln()
	}
}