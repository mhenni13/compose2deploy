# 🍵 Docker Compose → Kubernetes Converter

A powerful CLI tool that transforms Docker Compose files into Kubernetes manifests and optionally deploys them to a Kind cluster. Built with Go and featuring an intuitive TUI powered by the Huh library.

![Go](https://img.shields.io/badge/Go-1.19+-00ADD8?style=flat&logo=go)
![Kubernetes](https://img.shields.io/badge/Kubernetes-326CE5?style=flat&logo=kubernetes&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?style=flat&logo=docker&logoColor=white)

## ✨ Features

- 🔄 **Transform Docker Compose to Kubernetes** - Convert services, ports, environment variables, secrets, and configs
- 🚀 **One-Click Deployment** - Automatically create Kind clusters and deploy your applications  
- 🎯 **Interactive TUI** - Beautiful terminal interface with forms, validation, and real-time feedback
- ⚙️ **Flexible Configuration** - Override replicas, images, and cluster settings
- 🛡️ **Safe Operations** - Confirmation dialogs for destructive actions
- 📄 **Complete Manifest Generation** - Creates Deployments, Services, Secrets, and ConfigMaps
- 🔍 **Smart Validation** - File existence checks, input validation, and helpful error messages

## 🚀 Quick Start

### Prerequisites

1. **Go 1.19+** - [Install Go](https://golang.org/doc/install)
2. **Kind** - [Install Kind](https://kind.sigs.k8s.io/docs/user/quick-start/#installation)
3. **kubectl** - [Install kubectl](https://kubernetes.io/docs/tasks/tools/)
4. **Docker** - [Install Docker](https://docs.docker.com/get-docker/)

### Installation

```bash
# Clone the repository
git clone https://github.com/mhenni13/compose2deploy
cd compose2deploy

# Install dependencies
go mod tidy

# Build the application
go build -o compose2deploy

# Run the application
./compose2deploy
```

### Alternative: Direct Run

```bash
go run main.go
```

## 🎮 Usage

Launch the application and use the interactive menu:

```bash
./compose2deploy
```

### Main Menu Options

1. **🔄 Transform Compose → K8s manifests** - Generate Kubernetes YAML files
2. **🚀 Deploy Compose → K8s cluster** - Create cluster and deploy application
3. **💥 Destroy Kind cluster** - Remove existing Kind cluster
4. **👋 Exit** - Quit the application

### Transform Mode

Converts your Docker Compose file to Kubernetes manifests:

- **Input**: Docker Compose file path
- **Optional**: Replica count override
- **Optional**: Image override
- **Output**: Generated `.yaml` files in current directory

### Deploy Mode

Creates a Kind cluster and deploys your application:

- **Input**: All transform options + cluster name
- **Process**: Creates Kind cluster → Generates manifests → Applies to cluster
- **Result**: Running application in Kubernetes

### Destroy Mode

Safely removes Kind clusters:

- **Input**: Cluster name (auto-detects current cluster)
- **Safety**: Confirmation dialog prevents accidental deletion

## 📁 Example

### Sample Docker Compose File

```yaml
version: '3.8'
services:
  web:
    image: nginx:latest
    ports:
      - "8080:80"
    environment:
      - ENV=production
      - DEBUG=false
    secrets:
      - db_password
    configs:
      - nginx_config

  api:
    image: myapi:latest
    ports:
      - "3000:3000"
    environment:
      API_KEY: "secret123"
      DB_HOST: "postgres"

secrets:
  db_password:
    content: "supersecretpassword"

configs:
  nginx_config:
    content: "server { listen 80; }"
```

### Generated Kubernetes Manifests

The tool will generate:

- `web-deployment.yaml` - Deployment for nginx
- `web-service.yaml` - Service exposing port 8080
- `api-deployment.yaml` - Deployment for API
- `api-service.yaml` - Service exposing port 3000
- `db-password-secret.yaml` - Secret with base64 encoded password
- `nginx-config-config.yaml` - ConfigMap with nginx configuration

## 🔧 Advanced Features

### Supported Docker Compose Features

- ✅ **Services** - Image, ports, environment variables
- ✅ **Ports** - Host:container and container-only formats
- ✅ **Environment Variables** - Key-value pairs and array formats
- ✅ **Secrets** - Converted to Kubernetes Secrets (base64 encoded)
- ✅ **Configs** - Converted to Kubernetes ConfigMaps
- ✅ **Volume Mounts** - Automatic mounting for secrets and configs

### Kubernetes Resources Generated

- 📦 **Deployments** - With configurable replicas and resource limits
- 🌐 **Services** - ClusterIP services for port exposure
- 🔐 **Secrets** - Base64 encoded secret data
- ⚙️ **ConfigMaps** - Configuration data storage

### Naming Convention

The tool automatically sanitizes names to be Kubernetes-compliant:
- Converts to lowercase
- Replaces invalid characters with hyphens
- Trims leading/trailing special characters

## 🛠️ Configuration Options

### Replica Override
```
Default: 1 replica per deployment
Override: Specify any positive integer
Example: 3 (creates 3 replicas for all services)
```

### Image Override
```
Default: Uses images from compose file
Override: Replace all images with a single image
Example: myregistry/myapp:v2.0
```

### Cluster Naming
```
Default: Auto-generated (compose2k8s-12345)
Custom: Specify your own cluster name
Auto-detect: Uses current active Kind cluster
```

## 🔍 Troubleshooting

### Common Issues

**Kind not found**
```bash
# Install Kind
curl -Lo ./kind https://kind.sigs.k8s.io/dl/v0.20.0/kind-linux-amd64
chmod +x ./kind
sudo mv ./kind /usr/local/bin/kind
```

**kubectl not configured**
```bash
# Kind automatically configures kubectl context
kind create cluster --name test-cluster
kubectl cluster-info --context kind-test-cluster
```

**Docker not running**
```bash
# Start Docker daemon
sudo systemctl start docker
# Or on macOS/Windows, start Docker Desktop
```

**File not found**
- Ensure the Docker Compose file path is correct
- Use absolute paths if relative paths don't work
- Check file permissions

### Validation Errors

The tool provides helpful validation:
- ❌ **File doesn't exist** - Check the path
- ❌ **Invalid YAML** - Validate your compose file syntax
- ❌ **Invalid replica count** - Must be a positive integer
- ❌ **Empty cluster name** - Required for cluster operations

## 🤝 Contributing

Contributions are welcome! Here's how to get started:

1. **Fork the repository**
2. **Create a feature branch**: `git checkout -b feature/amazing-feature`
3. **Make your changes** and add tests
4. **Commit your changes**: `git commit -m 'Add amazing feature'`
5. **Push to the branch**: `git push origin feature/amazing-feature`
6. **Open a Pull Request**

### Development Setup

```bash
# Clone your fork
git clone https://github.com/mhenni13/compose2deploy
cd compose2deploy

# Install dependencies
go mod tidy

# Run tests
go test ./...

# Build and test
go build -o compose2deploy
./compose2deploy
```



## 🙏 Acknowledgments

- [Charm](https://charm.sh/) - For the beautiful Huh TUI library
- [Kind](https://kind.sigs.k8s.io/) - For local Kubernetes clusters
- [Go YAML v3](https://gopkg.in/yaml.v3) - For YAML processing

## 📊 Roadmap

- [ ] **Helm Chart Support** - Generate Helm charts
- [ ] **Multi-cluster Support** - Deploy to multiple clusters
- [ ] **Resource Limits** - Automatic resource limit calculation
- [ ] **Ingress Generation** - Create Ingress resources
- [ ] **Persistent Volumes** - Handle Docker volumes
- [ ] **Service Mesh** - Istio/Linkerd integration
- [ ] **GitOps Integration** - ArgoCD/Flux support


---

**Made with ❤️ and Go**
