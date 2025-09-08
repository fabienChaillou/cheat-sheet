# Makefile

# Image URL to use all building/pushing image targets
IMG ?= controller:latest

# Produce CRDs that work back to Kubernetes 1.11 (no version conversion)
CRD_OPTIONS ?= "crd:trivialVersions=true"

all: manager

# Build manager binary
manager: generate fmt vet
	go build -o bin/manager main.go

# Run tests
test: fmt vet
	go test ./... -coverprofile cover.out

# Run against the configured Kubernetes cluster in ~/.kube/config
run: generate fmt vet
	go run ./main.go

# Install CRDs into a cluster
install: manifests
	kustomize build config/crd | kubectl apply -f -

# Uninstall CRDs from a cluster
uninstall:
	kustomize build config/crd | kubectl delete -f -

# Deploy controller in the configured Kubernetes cluster in ~/.kube/config
deploy: manifests
	kustomize build config/default | kubectl apply -f -

# Undeploy controller
undeploy:
	kustomize build config/default | kubectl delete -f -

# Build the docker image
docker-build:
	docker build -t ${IMG} .

# Push the docker image
docker-push:
	docker push ${IMG}

# find or install kustomize
kustomize:
	@{ 	set -e ;	if ! [ -x "$$(command -v kustomize)" ]; then 		echo "Installing kustomize" ;		tmp_dir=$$(mktemp -d) ;		cd $$tmp_dir ;		curl -s https://api.github.com/repos/kubernetes-sigs/kustomize/releases/latest | 		grep browser_download | grep linux_amd64 | 		cut -d '"' -f 4 | wget -i - ;		tar zxvf kustomize_v* ;		mv kustomize /usr/local/bin ;	else echo "kustomize is already installed" ;	fi ;	}

# Generate code
generate: controller-gen
	controller-gen object:headerFile=hack/boilerplate.go.txt paths="./..."

# Generate manifests e.g. CRD, RBAC etc.
manifests: controller-gen
	controller-gen $(CRD_OPTIONS) rbac:roleName=manager-role webhook paths="./..." output:crd:artifacts:config=config/crd/bases

# Run go fmt against code
fmt:
	go fmt ./...

# Run go vet against code
vet:
	go vet ./...

# find or install controller-gen
controller-gen:
	@{ 	set -e ;	if ! [ -x "$$(command -v controller-gen)" ]; then 		echo "Installing controller-gen@v0.14.0" ;		GOBIN=$(shell pwd)/bin go install sigs.k8s.io/controller-tools/cmd/controller-gen@v0.14.0 ;	fi ;	}
