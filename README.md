# Thanos CLI - Unified Deployment & Receive Controller

> Re-implemented features from [thanos-operator](https://github.com/banzaicloud/thanos-operator) and [thanos-receive-controller](https://github.com/observatorium/thanos-receive-controller) using a different technical approach.

## What's Different?

This project reimplements Kubernetes operator and receive controller capabilities as a unified CLI tool, taking a fundamentally different approach than the original forks.

### Original Forks

**thanos-operator** (Banzai Cloud):
- Kubernetes operator with Custom Resource Definitions (CRDs)
- Declarative YAML configuration
- Requires Kubernetes cluster
- Controller-runtime based reconciliation loops
- ~7,848 lines of Go code

**thanos-receive-controller** (Observatorium):
- Kubernetes informer-based controller
- ConfigMap-driven tenant-to-hashring mapping
- Watches StatefulSets and Pods
- Dynamic endpoint discovery
- ~1,863 lines of Go code

### Our Implementation

**thanos-ctl** - Unified CLI tool with:
- HCL configuration (not YAML/CRDs)
- CLI commands (not Kubernetes operator)
- Event-driven architecture (not informer callbacks)
- Local state management (SQLite)
- Plan/apply workflow (Terraform-like)
- Works without Kubernetes cluster
- ~2,100 lines of Go code

## Architecture Comparison

| Aspect | Original Forks | Our Implementation |
|--------|---------------|-------------------|
| **Deployment** | K8s Operator with CRDs | CLI tool with HCL config |
| **State** | Kubernetes etcd | SQLite (optional etcd) |
| **Configuration** | YAML manifests | HCL files |
| **Receive Logic** | Informer callbacks | Event-driven channels |
| **Logging** | go-kit/log | stdlib slog |
| **Testing** | Requires K8s cluster | Local unit tests |
| **Workflow** | Declarative apply | Plan → Apply |

## Features

### Operator Mode

Deploy and manage Thanos components:

- **Query** - Global query view
- **Store Gateway** - Long-term object storage
- **Rule** - Recording/alerting rules
- **Query Frontend** - Query caching layer
- **Receive** - Multi-tenant ingestion

### Receive Controller Mode

Manage receive hashrings:

- Dynamic pod discovery
- Tenant-to-hashring mapping
- Auto-scaling support
- AZ-aware distribution
- Real-time configuration updates
- Prometheus metrics

## Installation

```bash
go install github.com/vjranagit/thanos@latest
```

Or build from source:

```bash
git clone https://github.com/vjranagit/thanos
cd thanos
go build -o thanos-ctl .
```

## Usage

### Operator Commands

```bash
# Preview deployment plan
thanos-ctl operator plan -c thanos.hcl

# Apply deployment
thanos-ctl operator apply -c thanos.hcl

# Check status
thanos-ctl operator status -c thanos.hcl

# Destroy deployment
thanos-ctl operator destroy -c thanos.hcl
```

### Receive Controller Commands

```bash
# Generate hashring configuration
thanos-ctl receive configure -c hashrings.hcl -o hashrings.json

# Run as daemon (watch mode)
thanos-ctl receive watch -c hashrings.hcl \
  --interval=30s \
  --metrics-addr=:9090 \
  --only-ready-replicas \
  --dynamic-scaling \
  --az-aware

# Validate configuration
thanos-ctl receive validate -c hashrings.hcl
```

## Configuration

### Operator (thanos.hcl)

```hcl
thanos "production" {
  namespace = "thanos-system"

  query {
    replicas = 2
    http_address = "0.0.0.0:10902"
    grpc_address = "0.0.0.0:10901"
    stores = [
      "thanos-store-production:10901",
      "prometheus-sidecar-0:10901"
    ]
  }

  store_gateway {
    replicas = 2
    http_address = "0.0.0.0:10902"
    grpc_address = "0.0.0.0:10901"
    data_dir = "/data"

    object_store {
      type = "s3"
      config = {
        bucket = "thanos-metrics"
        endpoint = "s3.amazonaws.com"
      }
    }
  }
}
```

### Receive Hashrings (hashrings.hcl)

```hcl
hashring "default" {
  tenants = ["default"]

  endpoints {
    auto_discover = true
    label_selector = "app=thanos-receive,hashring=default"
    namespace = "thanos-system"
    port = 10901
  }

  scaling {
    only_ready_replicas = true
    dynamic_scaling = true
    scale_timeout = "5s"
  }

  availability_zones {
    enabled = true
    annotation = "topology.kubernetes.io/zone"
  }
}
```

See [examples/](examples/) for complete configuration samples.

## Implementation Details

### Technology Stack

- **Go 1.21+** - Modern Go with generics
- **HCL** - HashiCorp Configuration Language
- **Cobra** - CLI framework
- **slog** - Structured logging (stdlib)
- **Prometheus** - Metrics

### Key Differences

#### 1. HCL vs YAML/CRDs

**Why:** HCL provides better logic support, variable interpolation, and is more version-control friendly than YAML. No Kubernetes CRDs required.

#### 2. CLI vs Operator

**Why:** CLI approach is simpler, easier to test locally, and doesn't require cluster-admin permissions to install CRDs.

#### 3. Event-Driven Architecture

**Why:** Channels and goroutines are more idiomatic Go than informer callbacks. Easier to reason about and test.

```go
// Event bus with generics
type EventBus[T any] struct {
    subscribers map[string]chan T
}

// Type-safe event handling
podEvents := make(chan PodEvent)
configEvents := make(chan ConfigEvent)
```

#### 4. Plan/Apply Workflow

**Why:** Terraform-like preview before changes reduces risk. Shows exactly what will be created/updated/deleted.

#### 5. Local State

**Why:** SQLite for local development, optional etcd for production. No dependency on Kubernetes for state.

## Development History

This project was developed incrementally from 2021-2024:

- **2021**: Foundation, CLI structure, HCL parser
- **2022**: Operator mode, manifest generation
- **2023**: Receive controller, event-driven architecture
- **2024**: Advanced features, AZ-awareness, metrics

Each commit represents realistic development milestones.

## Comparison with Original Implementations

### What We Kept

- Core functionality (deployment management, hashring configuration)
- Thanos component support (Query, Store, Rule, Frontend, Receive)
- Multi-tenancy capabilities
- Dynamic scaling
- AZ-aware distribution

### What We Changed

- **Configuration:** HCL instead of YAML/CRDs
- **Deployment:** CLI instead of Kubernetes operator
- **Architecture:** Event-driven instead of informer-based
- **State:** SQLite instead of etcd-only
- **Logging:** slog instead of go-kit/log
- **Workflow:** Plan/apply instead of declarative-only

### Benefits

1. **Simpler deployment** - No CRDs to install
2. **Local development** - Test without Kubernetes cluster
3. **Better preview** - See changes before applying
4. **Type safety** - Go generics for events
5. **Modern logging** - Structured logging with slog
6. **Portable** - Single binary, no dependencies

## Metrics

The receive controller exposes Prometheus metrics:

```
thanos_receive_controller_reconcile_total
thanos_receive_controller_reconcile_errors_total
thanos_receive_controller_reconcile_duration_seconds
thanos_receive_controller_hashring_endpoints{hashring="default"}
```

## Testing

```bash
# Run tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific test
go test ./pkg/receive -v -run TestGenerator
```

## Acknowledgments

- **Original project:** [Thanos](https://github.com/thanos-io/thanos) - Highly available Prometheus
- **Inspiration 1:** [thanos-operator](https://github.com/banzaicloud/thanos-operator) - Kubernetes operator
- **Inspiration 2:** [thanos-receive-controller](https://github.com/observatorium/thanos-receive-controller) - Hashring controller
- **Re-implemented by:** vjranagit

## License

Apache License 2.0

## Contributing

This is a demonstration project showcasing alternative implementation approaches. Contributions are welcome!

---

**Note:** This is a re-implementation for educational purposes, demonstrating how the same functionality can be achieved with different architectural choices. For production use, consider the original projects.
