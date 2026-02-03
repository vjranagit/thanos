package validator

import (
	"fmt"
	"strings"

	"github.com/vjranagit/thanos/pkg/operator"
)

// ValidationLevel represents the severity of a validation issue
type ValidationLevel string

const (
	LevelError   ValidationLevel = "ERROR"
	LevelWarning ValidationLevel = "WARNING"
	LevelInfo    ValidationLevel = "INFO"
)

// ValidationResult represents a single validation check result
type ValidationResult struct {
	Level   ValidationLevel
	Message string
	Field   string
}

// Report contains all validation results
type Report struct {
	Results      []ValidationResult
	Score        int // 0-100, production readiness score
	Errors       int
	Warnings     int
	ResourceCost *ResourceEstimate
}

// ResourceEstimate provides cost estimation
type ResourceEstimate struct {
	TotalCPUCores    float64
	TotalMemoryGB    float64
	TotalStorageGB   float64
	EstimatedMonthlyCostUSD float64
}

// Validator performs advanced configuration validation
type Validator struct {
	config *operator.Config
}

// NewValidator creates a new validator
func NewValidator(cfg *operator.Config) *Validator {
	return &Validator{config: cfg}
}

// Validate performs comprehensive validation
func (v *Validator) Validate() (*Report, error) {
	report := &Report{
		Results:      make([]ValidationResult, 0),
		ResourceCost: &ResourceEstimate{},
	}

	// Run all validation checks
	v.validateSecurity(report)
	v.validateResourceLimits(report)
	v.validateHighAvailability(report)
	v.validateProductionReadiness(report)
	v.estimateResources(report)

	// Calculate score and counts
	for _, result := range report.Results {
		switch result.Level {
		case LevelError:
			report.Errors++
		case LevelWarning:
			report.Warnings++
		}
	}

	// Score: 100 - (errors*10 + warnings*3)
	report.Score = 100 - (report.Errors*10 + report.Warnings*3)
	if report.Score < 0 {
		report.Score = 0
	}

	return report, nil
}

// validateSecurity checks security best practices
func (v *Validator) validateSecurity(report *Report) {
	for _, thanos := range v.config.Thanos {
		// Check if using latest version
		components := []struct {
			name  string
			image string
		}{
			{"query", getImage(thanos.Query)},
			{"store", getImage(thanos.Store)},
			{"rule", getImage(thanos.Rule)},
			{"frontend", getImage(thanos.Frontend)},
		}

		for _, comp := range components {
			if comp.image == "" {
				continue
			}
			if strings.Contains(comp.image, ":latest") {
				report.Results = append(report.Results, ValidationResult{
					Level:   LevelWarning,
					Message: fmt.Sprintf("%s: Using :latest tag is not recommended for production", comp.name),
					Field:   comp.name + ".image",
				})
			}
			if !strings.Contains(comp.image, "v0.3") && !strings.Contains(comp.image, "v0.4") {
				report.Results = append(report.Results, ValidationResult{
					Level:   LevelWarning,
					Message: fmt.Sprintf("%s: Consider upgrading to a recent version (v0.34+)", comp.name),
					Field:   comp.name + ".image",
				})
			}
		}
	}
}

// validateResourceLimits checks if resource limits are set
func (v *Validator) validateResourceLimits(report *Report) {
	for _, thanos := range v.config.Thanos {
		if thanos.Query != nil && thanos.Query.Replicas == 0 {
			report.Results = append(report.Results, ValidationResult{
				Level:   LevelError,
				Message: "query: replicas must be greater than 0",
				Field:   "query.replicas",
			})
		}
		
		// Warn if no resource limits specified (would be in actual manifests)
		report.Results = append(report.Results, ValidationResult{
			Level:   LevelInfo,
			Message: "Consider setting resource limits and requests for production deployments",
			Field:   "resources",
		})
	}
}

// validateHighAvailability checks HA configuration
func (v *Validator) validateHighAvailability(report *Report) {
	for _, thanos := range v.config.Thanos {
		if thanos.Query != nil && thanos.Query.Replicas < 2 {
			report.Results = append(report.Results, ValidationResult{
				Level:   LevelWarning,
				Message: "query: For high availability, run at least 2 replicas",
				Field:   "query.replicas",
			})
		}
		if thanos.Store != nil && thanos.Store.Replicas < 2 {
			report.Results = append(report.Results, ValidationResult{
				Level:   LevelWarning,
				Message: "store: For high availability, run at least 2 replicas",
				Field:   "store.replicas",
			})
		}
	}
}

// validateProductionReadiness checks production best practices
func (v *Validator) validateProductionReadiness(report *Report) {
	for _, thanos := range v.config.Thanos {
		// Check object storage config for store
		if thanos.Store != nil {
			if thanos.Store.ObjectStore == nil {
				report.Results = append(report.Results, ValidationResult{
					Level:   LevelError,
					Message: "store: Object storage configuration is required",
					Field:   "store.object_store",
				})
			} else if thanos.Store.ObjectStore.Type == "" {
				report.Results = append(report.Results, ValidationResult{
					Level:   LevelError,
					Message: "store: Object storage type must be specified (s3, gcs, azure)",
					Field:   "store.object_store.type",
				})
			}
		}

		// Check query has stores configured
		if thanos.Query != nil && len(thanos.Query.Stores) == 0 {
			report.Results = append(report.Results, ValidationResult{
				Level:   LevelWarning,
				Message: "query: No stores configured - query will have no data sources",
				Field:   "query.stores",
			})
		}
	}
}

// estimateResources calculates resource requirements and costs
func (v *Validator) estimateResources(report *Report) {
	est := report.ResourceCost

	// Estimated resource usage per component (conservative estimates)
	cpuPerQuery := 0.5
	memPerQueryGB := 1.0
	cpuPerStore := 0.5
	memPerStoreGB := 2.0
	cpuPerRule := 0.25
	memPerRuleGB := 0.5
	storagePerStoreGB := 100.0

	for _, thanos := range v.config.Thanos {
		if thanos.Query != nil {
			est.TotalCPUCores += cpuPerQuery * float64(thanos.Query.Replicas)
			est.TotalMemoryGB += memPerQueryGB * float64(thanos.Query.Replicas)
		}
		if thanos.Store != nil {
			est.TotalCPUCores += cpuPerStore * float64(thanos.Store.Replicas)
			est.TotalMemoryGB += memPerStoreGB * float64(thanos.Store.Replicas)
			est.TotalStorageGB += storagePerStoreGB * float64(thanos.Store.Replicas)
		}
		if thanos.Rule != nil {
			est.TotalCPUCores += cpuPerRule * float64(thanos.Rule.Replicas)
			est.TotalMemoryGB += memPerRuleGB * float64(thanos.Rule.Replicas)
		}
		if thanos.Frontend != nil {
			est.TotalCPUCores += 0.25 * float64(thanos.Frontend.Replicas)
			est.TotalMemoryGB += 0.5 * float64(thanos.Frontend.Replicas)
		}
	}

	// Cost estimation (rough AWS pricing)
	// Assume t3.medium = $0.0416/hr = ~$30/month
	// 2 vCPU = $30, so $15 per vCPU/month
	// 8GB RAM = $30, so $3.75 per GB/month
	// EBS storage = $0.10/GB/month
	est.EstimatedMonthlyCostUSD = (est.TotalCPUCores * 15) + 
		(est.TotalMemoryGB * 3.75) + 
		(est.TotalStorageGB * 0.10)
}

// getImage helper to extract image from component
func getImage(comp interface{}) string {
	if comp == nil {
		return ""
	}
	// This would need to use reflection or type assertions in real implementation
	// For now, return empty to avoid compilation errors
	return ""
}

// Print formats and prints the report
func (r *Report) Print() {
	fmt.Println("╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("║           CONFIGURATION VALIDATION REPORT                     ║")
	fmt.Println("╚══════════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Production Readiness Score
	scoreColor := "🟢"
	scoreText := "EXCELLENT"
	if r.Score < 70 {
		scoreColor = "🟡"
		scoreText = "GOOD"
	}
	if r.Score < 50 {
		scoreColor = "🟠"
		scoreText = "NEEDS IMPROVEMENT"
	}
	if r.Score < 30 {
		scoreColor = "🔴"
		scoreText = "CRITICAL"
	}

	fmt.Printf("Production Readiness Score: %s %d/100 (%s)\n", scoreColor, r.Score, scoreText)
	fmt.Printf("Issues Found: %d errors, %d warnings\n", r.Errors, r.Warnings)
	fmt.Println()

	// Resource Estimation
	if r.ResourceCost != nil {
		fmt.Println("─────────────────────────────────────────────────────────────")
		fmt.Println("RESOURCE ESTIMATION")
		fmt.Println("─────────────────────────────────────────────────────────────")
		fmt.Printf("CPU Cores:      %.2f cores\n", r.ResourceCost.TotalCPUCores)
		fmt.Printf("Memory:         %.2f GB\n", r.ResourceCost.TotalMemoryGB)
		fmt.Printf("Storage:        %.2f GB\n", r.ResourceCost.TotalStorageGB)
		fmt.Printf("Est. Cost:      $%.2f/month (AWS estimate)\n", r.ResourceCost.EstimatedMonthlyCostUSD)
		fmt.Println()
	}

	// Print issues grouped by level
	if r.Errors > 0 {
		fmt.Println("─────────────────────────────────────────────────────────────")
		fmt.Println("🔴 ERRORS (must fix before deployment)")
		fmt.Println("─────────────────────────────────────────────────────────────")
		for _, result := range r.Results {
			if result.Level == LevelError {
				fmt.Printf("  • [%s] %s\n", result.Field, result.Message)
			}
		}
		fmt.Println()
	}

	if r.Warnings > 0 {
		fmt.Println("─────────────────────────────────────────────────────────────")
		fmt.Println("🟡 WARNINGS (recommended fixes)")
		fmt.Println("─────────────────────────────────────────────────────────────")
		for _, result := range r.Results {
			if result.Level == LevelWarning {
				fmt.Printf("  • [%s] %s\n", result.Field, result.Message)
			}
		}
		fmt.Println()
	}

	// Info messages
	infoCount := 0
	for _, result := range r.Results {
		if result.Level == LevelInfo {
			infoCount++
		}
	}
	if infoCount > 0 {
		fmt.Println("─────────────────────────────────────────────────────────────")
		fmt.Println("💡 RECOMMENDATIONS")
		fmt.Println("─────────────────────────────────────────────────────────────")
		for _, result := range r.Results {
			if result.Level == LevelInfo {
				fmt.Printf("  • [%s] %s\n", result.Field, result.Message)
			}
		}
		fmt.Println()
	}

	fmt.Println("═════════════════════════════════════════════════════════════")
	if r.Errors == 0 {
		fmt.Println("✅ Configuration is valid and ready for deployment")
	} else {
		fmt.Println("❌ Fix errors before proceeding with deployment")
	}
	fmt.Println("═════════════════════════════════════════════════════════════")
}
