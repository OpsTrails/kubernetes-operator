# OpsTrails Kubernetes Operator

Kubernetes operator that automatically tracks deployment events in [OpsTrails](https://opstrails.dev).

## How It Works

The operator watches Kubernetes Deployments annotated with `opstrails.dev/track: "true"`. When a rollout completes (all replicas ready and updated), it creates an event in OpsTrails.

## Installation

### Via Helm

```bash
helm install opstrails-operator ./chart \
  --set opstrails.apiKey=ot_your_api_key \
  --namespace opstrails-system \
  --create-namespace
```

Or use an existing Kubernetes secret:

```bash
kubectl create secret generic opstrails-api-key \
  --from-literal=api-key=ot_your_api_key \
  -n opstrails-system

helm install opstrails-operator ./chart \
  --set opstrails.existingSecret=opstrails-api-key \
  --namespace opstrails-system
```

## Annotating Deployments

Add the `opstrails.dev/track: "true"` annotation to any Deployment you want to track:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: my-app
  annotations:
    opstrails.dev/track: "true"
    opstrails.dev/subject: "production"     # optional, defaults to namespace
    opstrails.dev/source: "//k8s/my-app"    # optional, defaults to //k8s/{namespace}/{name}
    opstrails.dev/type: "deployment"         # optional, defaults to "deployment"
spec:
  replicas: 3
  template:
    spec:
      containers:
        - name: my-app
          image: my-app:v1.2.3  # version is extracted from the image tag
```

## Event Mapping

| Field | Value |
|-------|-------|
| `type` | `opstrails.dev/type` annotation or `"deployment"` |
| `source` | `opstrails.dev/source` annotation or `//k8s/{namespace}/{name}` |
| `subject` | `opstrails.dev/subject` annotation or namespace |
| `version` | Container image tag (e.g. `v1.2.3`) |
| `data.namespace` | Deployment namespace |
| `data.deployment` | Deployment name |
| `data.replicas` | Desired replica count |

## Configuration

### Helm Values

| Value | Default | Description |
|-------|---------|-------------|
| `opstrails.apiKey` | `""` | OpsTrails API key |
| `opstrails.apiUrl` | `""` | API URL (defaults to https://api.opstrails.dev) |
| `opstrails.existingSecret` | `""` | Use existing K8s secret for API key |
| `image.repository` | `ghcr.io/opstrails/kubernetes-operator` | Container image |
| `image.tag` | Chart appVersion | Image tag |
| `resources.limits.cpu` | `100m` | CPU limit |
| `resources.limits.memory` | `128Mi` | Memory limit |

## License

MIT
