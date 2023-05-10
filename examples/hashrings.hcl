// Default hashring for default tenant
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
    enabled = false
  }
}

// Tenant A hashring
hashring "tenant-a" {
  tenants = ["tenant-a", "tenant-a-dev"]

  endpoints {
    auto_discover = true
    label_selector = "app=thanos-receive,hashring=tenant-a"
    namespace = "thanos-system"
    port = 10901
  }

  scaling {
    only_ready_replicas = true
    dynamic_scaling = true
    scale_timeout = "10s"
  }

  availability_zones {
    enabled = true
    annotation = "topology.kubernetes.io/zone"
  }
}

// Tenant B hashring with static endpoints
hashring "tenant-b" {
  tenants = ["tenant-b"]

  endpoints {
    static = [
      "receive-tenant-b-0.thanos-receive:10901",
      "receive-tenant-b-1.thanos-receive:10901",
      "receive-tenant-b-2.thanos-receive:10901",
    ]
    port = 10901
  }

  scaling {
    only_ready_replicas = false
    dynamic_scaling = false
  }

  availability_zones {
    enabled = false
  }
}
