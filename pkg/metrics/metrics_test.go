package metrics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCollectorRecordDeployment(t *testing.T) {
	c := NewCollector()

	c.RecordDeployment(true)
	c.RecordDeployment(false)

	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.deployments != 2 {
		t.Errorf("Expected 2 deployments, got %d", c.deployments)
	}
	if c.deploymentErrors != 1 {
		t.Errorf("Expected 1 error, got %d", c.deploymentErrors)
	}
}

func TestCollectorUpdateComponentStatus(t *testing.T) {
	c := NewCollector()

	c.UpdateComponentStatus("query", 2, true)
	c.UpdateComponentStatus("store", 3, false)

	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(c.componentStatus) != 2 {
		t.Errorf("Expected 2 components, got %d", len(c.componentStatus))
	}

	query := c.componentStatus["query"]
	if query.Replicas != 2 || !query.Healthy {
		t.Error("Query component status incorrect")
	}

	store := c.componentStatus["store"]
	if store.Replicas != 3 || store.Healthy {
		t.Error("Store component status incorrect")
	}
}

func TestServeMetrics(t *testing.T) {
	c := NewCollector()
	c.RecordDeployment(true)
	c.RecordValidation(true)
	c.UpdateComponentStatus("query", 2, true)

	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()

	c.ServeMetrics(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	body := w.Body.String()
	if !strings.Contains(body, "thanos_ctl_deployments_total") {
		t.Error("Metrics output missing deployment counter")
	}
	if !strings.Contains(body, "thanos_ctl_component_healthy") {
		t.Error("Metrics output missing component health")
	}
}

func TestServeDashboard(t *testing.T) {
	c := NewCollector()
	c.RecordDeployment(true)
	c.UpdateComponentStatus("query", 2, true)

	req := httptest.NewRequest("GET", "/dashboard", nil)
	w := httptest.NewRecorder()

	c.ServeDashboard(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	body := w.Body.String()
	if !strings.Contains(body, "Thanos CLI Dashboard") {
		t.Error("Dashboard missing title")
	}
	if !strings.Contains(body, "query") {
		t.Error("Dashboard missing component")
	}
}

func TestServeStatus(t *testing.T) {
	c := NewCollector()
	c.RecordDeployment(true)

	req := httptest.NewRequest("GET", "/api/status", nil)
	w := httptest.NewRecorder()

	c.ServeStatus(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	contentType := resp.Header.Get("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		t.Errorf("Expected JSON content type, got %s", contentType)
	}
}

func TestMetricsIntegration(t *testing.T) {
	c := NewCollector()

	// Simulate some activity
	for i := 0; i < 5; i++ {
		c.RecordDeployment(true)
	}
	c.RecordDeployment(false) // One failure

	for i := 0; i < 10; i++ {
		c.RecordValidation(true)
	}
	c.RecordValidation(false) // One failure

	c.UpdateComponentStatus("query", 2, true)
	c.UpdateComponentStatus("store", 3, true)
	c.UpdateComponentStatus("rule", 1, false)

	// Test metrics endpoint
	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()
	c.ServeMetrics(w, req)

	metrics := w.Body.String()

	// Verify metrics content
	if !strings.Contains(metrics, "thanos_ctl_deployments_total 6") {
		t.Error("Expected 6 total deployments in metrics")
	}
	if !strings.Contains(metrics, "thanos_ctl_deployment_errors_total 1") {
		t.Error("Expected 1 deployment error in metrics")
	}
	if !strings.Contains(metrics, "thanos_ctl_validations_total 11") {
		t.Error("Expected 11 validations in metrics")
	}
}

func BenchmarkRecordDeployment(b *testing.B) {
	c := NewCollector()
	for i := 0; i < b.N; i++ {
		c.RecordDeployment(true)
	}
}

func BenchmarkServeMetrics(b *testing.B) {
	c := NewCollector()
	c.RecordDeployment(true)
	c.UpdateComponentStatus("query", 2, true)

	req := httptest.NewRequest("GET", "/metrics", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		c.ServeMetrics(w, req)
	}
}
