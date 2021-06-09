package manifests

import (
	"fmt"

	"github.com/vjranagit/thanos/pkg/config"
)

// GenerateRule generates manifests for Thanos Rule
func GenerateRule(thanos *config.ThanosConfig) ([]Resource, error) {
	if thanos.Rule == nil {
		return nil, nil
	}

	resources := make([]Resource, 0)

	statefulset := fmt.Sprintf(`apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: thanos-rule-%s
  namespace: %s
spec:
  replicas: %d
  serviceName: thanos-rule-%s
  selector:
    matchLabels:
      app: thanos-rule
  template:
    spec:
      containers:
      - name: thanos-rule
        image: quay.io/thanos/thanos:v0.34.0
        args:
        - rule
        - --data-dir=%s
        - --query=%s
`, thanos.Name, thanos.Namespace, thanos.Rule.Replicas, thanos.Name, thanos.Rule.DataDir, thanos.Rule.QueryURL)

	resources = append(resources, Resource{
		Kind:      "StatefulSet",
		Name:      fmt.Sprintf("thanos-rule-%s", thanos.Name),
		Namespace: thanos.Namespace,
		Manifest:  []byte(statefulset),
	})

	return resources, nil
}

// GenerateFrontend generates manifests for Query Frontend
func GenerateFrontend(thanos *config.ThanosConfig) ([]Resource, error) {
	if thanos.Frontend == nil {
		return nil, nil
	}

	resources := make([]Resource, 0)

	deployment := fmt.Sprintf(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: thanos-frontend-%s
  namespace: %s
spec:
  replicas: %d
  selector:
    matchLabels:
      app: thanos-frontend
  template:
    spec:
      containers:
      - name: thanos-frontend
        image: quay.io/thanos/thanos:v0.34.0
        args:
        - query-frontend
        - --http-address=%s
`, thanos.Name, thanos.Namespace, thanos.Frontend.Replicas, thanos.Frontend.HTTPAddress)

	resources = append(resources, Resource{
		Kind:      "Deployment",
		Name:      fmt.Sprintf("thanos-frontend-%s", thanos.Name),
		Namespace: thanos.Namespace,
		Manifest:  []byte(deployment),
	})

	return resources, nil
}
