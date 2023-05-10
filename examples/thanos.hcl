// Example Thanos deployment configuration
thanos "production" {
  namespace = "thanos-system"

  query {
    replicas = 2
    http_address = "0.0.0.0:10902"
    grpc_address = "0.0.0.0:10901"
    log_level = "info"

    stores = [
      "thanos-store-production:10901",
      "prometheus-sidecar-0:10901",
      "prometheus-sidecar-1:10901",
    ]

    image = "quay.io/thanos/thanos:v0.34.0"
  }

  store_gateway {
    replicas = 2
    http_address = "0.0.0.0:10902"
    grpc_address = "0.0.0.0:10901"
    data_dir = "/data"

    object_store {
      type = "s3"
      config = {
        bucket = "thanos-metrics-prod"
        endpoint = "s3.amazonaws.com"
        region = "us-east-1"
      }
    }

    image = "quay.io/thanos/thanos:v0.34.0"
  }

  rule {
    replicas = 1
    http_address = "0.0.0.0:10902"
    grpc_address = "0.0.0.0:10901"
    data_dir = "/data"

    rule_files = [
      "/etc/thanos/rules/*.yaml",
    ]

    query_url = "http://thanos-query-production:10902"
    image = "quay.io/thanos/thanos:v0.34.0"
  }

  query_frontend {
    replicas = 2
    http_address = "0.0.0.0:9090"
    query_url = "http://thanos-query-production:10902"
    image = "quay.io/thanos/thanos:v0.34.0"
  }

  receive {
    hashrings = ["default", "tenant-a", "tenant-b"]
    replication_factor = 3
    image = "quay.io/thanos/thanos:v0.34.0"
  }
}
