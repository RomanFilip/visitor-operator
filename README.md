# Visitor Operator

![CI Status](https://github.com/RomanFilip/visitor-operator/actions/workflows/ci.yml/badge.svg)

A Kubernetes Operator built in Go that manages a self-healing, multi-tier visitor counter application.

## Overview

**The Problem:** Manually managing app-database dependencies and scaling is error-prone.

**The Solution:** A custom controller that automates the deployment of a Go API and Redis, ensuring the state always matches the user's requirements.

**Tech Stack:** Go, Docker, Kubernetes (Kind/OpenShift), Operator SDK, Redis, Prometheus.

### Key Features

- **Custom Resource Definition (CRD):** Extends the K8s API with VisitorCounter
- **Reconciliation Loop:** Logic to detect and fix "Configuration Drift"
- **Garbage Collection:** Automatic cleanup using OwnerReferences
- **Observability:** Integrated Liveness and Readiness probes

## Getting Started

### Prerequisites
- Go version v1.24.0+
- Docker version 17.03+
- kubectl version v1.11.3+
- Access to a Kubernetes v1.11.3+ cluster
- Operator SDK

## Local Development Setup

Follow these steps to run the operator in a local development environment using Kind.

### 1. Prepare the Cluster
Create a local Kubernetes cluster using `kind`:
```bash
kind create cluster --name lab
```

### 2. Build & Load the Application
```bash
# Build the Go API image
docker build -t visitor-v2 .

# Load it into the Kind node
kind load docker-image visitor-v2 --name lab
```

### 3. Install the CRDs
```bash
make install
```

### 4. Run the Controller
```bash
make run
```

### 5. Create the Custom Resource
In a new terminal, apply the sample:
```bash
kubectl apply -f config/samples/my_visitor_request.yaml
```

### 6. Verify the Deployment
```bash
# Check Pods (should see 3 replicas if using the sample)
kubectl get pods

# Check the Custom Resource status
kubectl get visitorcounter
```

### Local Cleanup
```bash
# To remove the resources and the cluster
kubectl delete -f config/samples/my_visitor_request.yaml
kind delete cluster --name lab
```

## Production Deployment

### Build and Push Image

Build and push your image to the location specified by `IMG`:

```sh
make docker-build docker-push IMG=<some-registry>/visitor-operator:tag
```

**NOTE:** This image ought to be published in the personal registry you specified.
Make sure you have the proper permission to the registry if the above commands don't work.

### Deploy to Cluster

**Install the CRDs into the cluster:**

```sh
make install
```

**Deploy the Manager to the cluster with the image specified by `IMG`:**

```sh
make deploy IMG=<some-registry>/visitor-operator:tag
```

> **NOTE**: If you encounter RBAC errors, you may need to grant yourself cluster-admin
privileges or be logged in as admin.

**Create instances of your solution:**

You can apply the samples (examples) from the config/sample:

```sh
kubectl apply -k config/samples/
```

>**NOTE**: Ensure that the samples has default values to test it out.

## Uninstall

**Delete the instances (CRs) from the cluster:**

```sh
kubectl delete -k config/samples/
```

**Delete the APIs(CRDs) from the cluster:**

```sh
make uninstall
```

**UnDeploy the controller from the cluster:**

```sh
make undeploy
```

## Project Distribution

Following the options to release and provide this solution to the users.

### By Providing a Bundle with all YAML Files

1. Build the installer for the image built and published in the registry:

```sh
make build-installer IMG=<some-registry>/visitor-operator:tag
```

**NOTE:** The makefile target mentioned above generates an 'install.yaml'
file in the dist directory. This file contains all the resources built
with Kustomize, which are necessary to install this project without its
dependencies.

2. Using the installer

Users can just run 'kubectl apply -f <URL for YAML BUNDLE>' to install
the project, i.e.:

```sh
kubectl apply -f https://raw.githubusercontent.com/<org>/visitor-operator/<tag or branch>/dist/install.yaml
```

### By Providing a Helm Chart

1. Build the chart using the optional helm plugin

```sh
operator-sdk edit --plugins=helm/v1-alpha
```

2. See that a chart was generated under 'dist/chart', and users
can obtain this solution from there.

**NOTE:** If you change the project, you need to update the Helm Chart
using the same command above to sync the latest changes. Furthermore,
if you create webhooks, you need to use the above command with
the '--force' flag and manually ensure that any custom configuration
previously added to 'dist/chart/values.yaml' or 'dist/chart/manager/manager.yaml'
is manually re-applied afterwards.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

**NOTE:** Run `make help` for more information on all potential `make` targets

More information can be found via the [Kubebuilder Documentation](https://book.kubebuilder.io/introduction.html)

## License

Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.