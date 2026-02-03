package metrics

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"sync"
	"time"
)

// Collector collects and exposes metrics
type Collector struct {
	mu                sync.RWMutex
	deployments       int64
	deploymentErrors  int64
	lastDeployment    time.Time
	componentStatus   map[string]ComponentStatus
	configValidations int64
	validationErrors  int64
}

// ComponentStatus represents the status of a Thanos component
type ComponentStatus struct {
	Name      string
	Replicas  int
	Healthy   bool
	LastCheck time.Time
}

// NewCollector creates a new metrics collector
func NewCollector() *Collector {
	return &Collector{
		componentStatus: make(map[string]ComponentStatus),
	}
}

// RecordDeployment records a deployment
func (c *Collector) RecordDeployment(success bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.deployments++
	if !success {
		c.deploymentErrors++
	}
	c.lastDeployment = time.Now()
}

// RecordValidation records a configuration validation
func (c *Collector) RecordValidation(success bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.configValidations++
	if !success {
		c.validationErrors++
	}
}

// UpdateComponentStatus updates the status of a component
func (c *Collector) UpdateComponentStatus(name string, replicas int, healthy bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.componentStatus[name] = ComponentStatus{
		Name:      name,
		Replicas:  replicas,
		Healthy:   healthy,
		LastCheck: time.Now(),
	}
}

// ServeMetrics serves Prometheus-format metrics
func (c *Collector) ServeMetrics(w http.ResponseWriter, r *http.Request) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	w.Header().Set("Content-Type", "text/plain")

	fmt.Fprintf(w, "# HELP thanos_ctl_deployments_total Total number of deployments\n")
	fmt.Fprintf(w, "# TYPE thanos_ctl_deployments_total counter\n")
	fmt.Fprintf(w, "thanos_ctl_deployments_total %d\n\n", c.deployments)

	fmt.Fprintf(w, "# HELP thanos_ctl_deployment_errors_total Total number of deployment errors\n")
	fmt.Fprintf(w, "# TYPE thanos_ctl_deployment_errors_total counter\n")
	fmt.Fprintf(w, "thanos_ctl_deployment_errors_total %d\n\n", c.deploymentErrors)

	fmt.Fprintf(w, "# HELP thanos_ctl_validations_total Total number of config validations\n")
	fmt.Fprintf(w, "# TYPE thanos_ctl_validations_total counter\n")
	fmt.Fprintf(w, "thanos_ctl_validations_total %d\n\n", c.configValidations)

	fmt.Fprintf(w, "# HELP thanos_ctl_validation_errors_total Total number of validation errors\n")
	fmt.Fprintf(w, "# TYPE thanos_ctl_validation_errors_total counter\n")
	fmt.Fprintf(w, "thanos_ctl_validation_errors_total %d\n\n", c.validationErrors)

	for name, status := range c.componentStatus {
		healthValue := 0
		if status.Healthy {
			healthValue = 1
		}
		fmt.Fprintf(w, "# HELP thanos_ctl_component_healthy Component health status\n")
		fmt.Fprintf(w, "# TYPE thanos_ctl_component_healthy gauge\n")
		fmt.Fprintf(w, "thanos_ctl_component_healthy{component=\"%s\"} %d\n\n", name, healthValue)

		fmt.Fprintf(w, "# HELP thanos_ctl_component_replicas Component replica count\n")
		fmt.Fprintf(w, "# TYPE thanos_ctl_component_replicas gauge\n")
		fmt.Fprintf(w, "thanos_ctl_component_replicas{component=\"%s\"} %d\n\n", name, status.Replicas)
	}
}

// ServeDashboard serves an HTML dashboard
func (c *Collector) ServeDashboard(w http.ResponseWriter, r *http.Request) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	data := struct {
		Deployments       int64
		DeploymentErrors  int64
		LastDeployment    string
		ConfigValidations int64
		ValidationErrors  int64
		Components        []ComponentStatus
		UpdateTime        string
	}{
		Deployments:       c.deployments,
		DeploymentErrors:  c.deploymentErrors,
		ConfigValidations: c.configValidations,
		ValidationErrors:  c.validationErrors,
		UpdateTime:        time.Now().Format("2006-01-02 15:04:05"),
	}

	if !c.lastDeployment.IsZero() {
		data.LastDeployment = c.lastDeployment.Format("2006-01-02 15:04:05")
	} else {
		data.LastDeployment = "Never"
	}

	for _, status := range c.componentStatus {
		data.Components = append(data.Components, status)
	}

	tmpl := template.Must(template.New("dashboard").Parse(dashboardTemplate))
	w.Header().Set("Content-Type", "text/html")
	tmpl.Execute(w, data)
}

// ServeStatus serves JSON status
func (c *Collector) ServeStatus(w http.ResponseWriter, r *http.Request) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	status := map[string]interface{}{
		"deployments":        c.deployments,
		"deployment_errors":  c.deploymentErrors,
		"last_deployment":    c.lastDeployment,
		"config_validations": c.configValidations,
		"validation_errors":  c.validationErrors,
		"components":         c.componentStatus,
		"timestamp":          time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

// StartServer starts the metrics HTTP server
func (c *Collector) StartServer(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", c.ServeMetrics)
	mux.HandleFunc("/dashboard", c.ServeDashboard)
	mux.HandleFunc("/", c.ServeDashboard) // Default to dashboard
	mux.HandleFunc("/api/status", c.ServeStatus)

	fmt.Printf("🎯 Metrics server starting on %s\n", addr)
	fmt.Printf("   Dashboard: http://%s/dashboard\n", addr)
	fmt.Printf("   Metrics:   http://%s/metrics\n", addr)
	fmt.Printf("   API:       http://%s/api/status\n", addr)

	return http.ListenAndServe(addr, mux)
}

const dashboardTemplate = `
<!DOCTYPE html>
<html>
<head>
    <title>Thanos CLI Dashboard</title>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            background: #0f172a;
            color: #e2e8f0;
            padding: 2rem;
        }
        .container { max-width: 1200px; margin: 0 auto; }
        h1 {
            font-size: 2.5rem;
            margin-bottom: 0.5rem;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
        }
        .subtitle { color: #94a3b8; margin-bottom: 2rem; }
        .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 1.5rem; margin-bottom: 2rem; }
        .card {
            background: #1e293b;
            border-radius: 12px;
            padding: 1.5rem;
            box-shadow: 0 4px 6px rgba(0,0,0,0.3);
            border: 1px solid #334155;
        }
        .card-title { color: #94a3b8; font-size: 0.875rem; margin-bottom: 0.5rem; text-transform: uppercase; letter-spacing: 0.05em; }
        .card-value { font-size: 2.5rem; font-weight: 700; margin-bottom: 0.25rem; }
        .card-label { color: #64748b; font-size: 0.875rem; }
        .success { color: #10b981; }
        .error { color: #ef4444; }
        .warning { color: #f59e0b; }
        .components {
            background: #1e293b;
            border-radius: 12px;
            padding: 1.5rem;
            box-shadow: 0 4px 6px rgba(0,0,0,0.3);
            border: 1px solid #334155;
        }
        .component-table { width: 100%; border-collapse: collapse; margin-top: 1rem; }
        .component-table th { text-align: left; padding: 0.75rem; background: #0f172a; color: #94a3b8; font-weight: 600; border-bottom: 2px solid #334155; }
        .component-table td { padding: 0.75rem; border-bottom: 1px solid #334155; }
        .status-badge {
            display: inline-block;
            padding: 0.25rem 0.75rem;
            border-radius: 9999px;
            font-size: 0.75rem;
            font-weight: 600;
        }
        .status-healthy { background: #10b98120; color: #10b981; }
        .status-unhealthy { background: #ef444420; color: #ef4444; }
        .footer { text-align: center; margin-top: 2rem; color: #64748b; font-size: 0.875rem; }
        .refresh { margin-top: 1rem; }
        .refresh button {
            background: #667eea;
            color: white;
            border: none;
            padding: 0.5rem 1rem;
            border-radius: 6px;
            cursor: pointer;
            font-weight: 600;
        }
        .refresh button:hover { background: #5568d3; }
    </style>
    <script>
        function refreshPage() {
            location.reload();
        }
        setTimeout(refreshPage, 30000); // Auto-refresh every 30s
    </script>
</head>
<body>
    <div class="container">
        <h1>⚡ Thanos CLI Dashboard</h1>
        <p class="subtitle">Real-time monitoring and metrics</p>

        <div class="grid">
            <div class="card">
                <div class="card-title">Total Deployments</div>
                <div class="card-value success">{{.Deployments}}</div>
                <div class="card-label">Successful operations</div>
            </div>
            <div class="card">
                <div class="card-title">Deployment Errors</div>
                <div class="card-value error">{{.DeploymentErrors}}</div>
                <div class="card-label">Failed operations</div>
            </div>
            <div class="card">
                <div class="card-title">Last Deployment</div>
                <div class="card-value" style="font-size: 1.25rem;">{{.LastDeployment}}</div>
                <div class="card-label">Most recent activity</div>
            </div>
            <div class="card">
                <div class="card-title">Config Validations</div>
                <div class="card-value">{{.ConfigValidations}}</div>
                <div class="card-label">{{.ValidationErrors}} errors found</div>
            </div>
        </div>

        <div class="components">
            <h2 style="margin-bottom: 1rem;">Component Status</h2>
            {{if .Components}}
            <table class="component-table">
                <thead>
                    <tr>
                        <th>Component</th>
                        <th>Replicas</th>
                        <th>Status</th>
                        <th>Last Check</th>
                    </tr>
                </thead>
                <tbody>
                    {{range .Components}}
                    <tr>
                        <td><strong>{{.Name}}</strong></td>
                        <td>{{.Replicas}}</td>
                        <td>
                            {{if .Healthy}}
                            <span class="status-badge status-healthy">● Healthy</span>
                            {{else}}
                            <span class="status-badge status-unhealthy">● Unhealthy</span>
                            {{end}}
                        </td>
                        <td>{{.LastCheck.Format "15:04:05"}}</td>
                    </tr>
                    {{end}}
                </tbody>
            </table>
            {{else}}
            <p style="color: #64748b; text-align: center; padding: 2rem;">No components deployed yet</p>
            {{end}}
        </div>

        <div class="refresh">
            <button onclick="refreshPage()">🔄 Refresh Now</button>
            <span style="color: #64748b; margin-left: 1rem; font-size: 0.875rem;">Auto-refresh: 30s</span>
        </div>

        <div class="footer">
            <p>Updated: {{.UpdateTime}} | <a href="/metrics" style="color: #667eea;">Prometheus Metrics</a> | <a href="/api/status" style="color: #667eea;">JSON API</a></p>
        </div>
    </div>
</body>
</html>
`
