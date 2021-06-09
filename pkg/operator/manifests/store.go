package manifests

import (
	"fmt"

	"github.com/vjranagit/thanos/pkg/config"
)

// GenerateStore generates Kubernetes manifests for Thanos Store Gateway
func GenerateStore(thanos *config.ThanosConfig) ([]Resource, error) {
	if thanos.Store == nil {
		return nil, nil
	}

	resources := make([]Resource, 0)

	// StatefulSet
	statefulset := generateStoreStatefulSet(thanos)
	resources = append(resources, Resource{
		Kind:      "StatefulSet",
		Name:      fmt.Sprintf("thanos-store-%s", thanos.Name),
		Namespace: thanos.Namespace,
		Manifest:  []byte(statefulset),
	})

	// Service
	service := generateStoreService(thanos)
	resources = append(resources, Resource{
		Kind:      "Service",
		Name:      fmt.Sprintf("thanos-store-%s", thanos.Name),
		Namespace: thanos.Namespace,
		Manifest:  []byte(service),
	})

	return resources, nil
}

func generateStoreStatefulSet(thanos *config.ThanosConfig) string {
	image := thanos.Store.Image
	if image == "" {
		image = "quay.io/thanos/thanos:v0.34.0"
	}

	return fmt.Sprintf(`apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: thanos-store-%s
  namespace: %s
spec:
  replicas: %d
  serviceName: thanos-store-%s
  selector:
    matchLabels:
      app: thanos-store
      instance: %s
  template:
    metadata:
      labels:
        app: thanos-store
        instance: %s
    spec:
      containers:
      - name: thanos-store
        image: %s
        args:
        - store
        - --data-dir=%s
        - --http-address=%s
        - --grpc-address=%s
        volumeMounts:
        - name: data
          mountPath: %s
  volumeClaimTemplates:
  - metadata:
      name: data
    spec:
      accessModes: ["ReadWriteOnce"]
      resources:
        requests:
          storage: 10Gi
`, thanos.Name, thanos.Namespace, thanos.Store.Replicas, thanos.Name, thanos.Name, thanos.Name, image, thanos.Store.DataDir, thanos.Store.HTTPAddress, thanos.Store.GRPCAddress, thanos.Store.DataDir)
}

func generateStoreService(thanos *config.ThanosConfig) string {
	return fmt.Sprintf(`apiVersion: v1
kind: Service
metadata:
  name: thanos-store-%s
  namespace: %s
spec:
  clusterIP: None
  selector:
    app: thanos-store
    instance: %s
  ports:
  - name: http
    port: 10902
  - name: grpc
    port: 10901
`, thanos.Name, thanos.Namespace, thanos.Name)
}
