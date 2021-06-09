package manifests

import (
	"fmt"

	"github.com/vjranagit/thanos/pkg/config"
)

// Resource represents a Kubernetes resource
type Resource struct {
	Kind      string
	Name      string
	Namespace string
	Manifest  []byte
}

// GenerateQuery generates Kubernetes manifests for Thanos Query
func GenerateQuery(thanos *config.ThanosConfig) ([]Resource, error) {
	if thanos.Query == nil {
		return nil, nil
	}

	resources := make([]Resource, 0)

	// Deployment
	deployment := generateQueryDeployment(thanos)
	resources = append(resources, Resource{
		Kind:      "Deployment",
		Name:      fmt.Sprintf("thanos-query-%s", thanos.Name),
		Namespace: thanos.Namespace,
		Manifest:  []byte(deployment),
	})

	// Service
	service := generateQueryService(thanos)
	resources = append(resources, Resource{
		Kind:      "Service",
		Name:      fmt.Sprintf("thanos-query-%s", thanos.Name),
		Namespace: thanos.Namespace,
		Manifest:  []byte(service),
	})

	return resources, nil
}

func generateQueryDeployment(thanos *config.ThanosConfig) string {
	image := thanos.Query.Image
	if image == "" {
		image = "quay.io/thanos/thanos:v0.34.0"
	}

	logLevel := thanos.Query.LogLevel
	if logLevel == "" {
		logLevel = "info"
	}

	// Simplified template - in real implementation use text/template
	return fmt.Sprintf(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: thanos-query-%s
  namespace: %s
spec:
  replicas: %d
  selector:
    matchLabels:
      app: thanos-query
      instance: %s
  template:
    metadata:
      labels:
        app: thanos-query
        instance: %s
    spec:
      containers:
      - name: thanos-query
        image: %s
        args:
        - query
        - --log.level=%s
        - --http-address=%s
        - --grpc-address=%s
        ports:
        - name: http
          containerPort: 10902
        - name: grpc
          containerPort: 10901
`, thanos.Name, thanos.Namespace, thanos.Query.Replicas, thanos.Name, thanos.Name, image, logLevel, thanos.Query.HTTPAddress, thanos.Query.GRPCAddress)
}

func generateQueryService(thanos *config.ThanosConfig) string {
	return fmt.Sprintf(`apiVersion: v1
kind: Service
metadata:
  name: thanos-query-%s
  namespace: %s
spec:
  selector:
    app: thanos-query
    instance: %s
  ports:
  - name: http
    port: 10902
    targetPort: http
  - name: grpc
    port: 10901
    targetPort: grpc
`, thanos.Name, thanos.Namespace, thanos.Name)
}
