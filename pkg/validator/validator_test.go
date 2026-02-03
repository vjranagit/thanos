package validator

import (
	"testing"

	"github.com/vjranagit/thanos/pkg/config"
	"github.com/vjranagit/thanos/pkg/operator"
)

func TestValidatorBasic(t *testing.T) {
	cfg := &operator.Config{
		Thanos: []config.ThanosConfig{
			{
				Name:      "test",
				Namespace: "thanos",
				Query: &config.QueryConfig{
					Replicas:    2,
					HTTPAddress: "0.0.0.0:10902",
					Stores:      []string{"store:10901"},
				},
			},
		},
	}

	validator := NewValidator(cfg)
	report, err := validator.Validate()
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}

	if report.Score < 0 || report.Score > 100 {
		t.Errorf("Invalid score: %d (expected 0-100)", report.Score)
	}

	if report.ResourceCost == nil {
		t.Error("Expected resource cost estimate")
	}
}

func TestValidatorErrors(t *testing.T) {
	cfg := &operator.Config{
		Thanos: []config.ThanosConfig{
			{
				Name:      "test",
				Namespace: "thanos",
				Query: &config.QueryConfig{
					Replicas: 0, // Invalid
				},
			},
		},
	}

	validator := NewValidator(cfg)
	report, err := validator.Validate()
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}

	if report.Errors == 0 {
		t.Error("Expected errors for invalid config")
	}
}

func TestResourceEstimation(t *testing.T) {
	cfg := &operator.Config{
		Thanos: []config.ThanosConfig{
			{
				Name:      "test",
				Namespace: "thanos",
				Query: &config.QueryConfig{
					Replicas: 2,
				},
				Store: &config.StoreConfig{
					Replicas: 2,
				},
			},
		},
	}

	validator := NewValidator(cfg)
	report, err := validator.Validate()
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}

	if report.ResourceCost.TotalCPUCores == 0 {
		t.Error("Expected non-zero CPU estimate")
	}
	if report.ResourceCost.TotalMemoryGB == 0 {
		t.Error("Expected non-zero memory estimate")
	}
	if report.ResourceCost.EstimatedMonthlyCostUSD == 0 {
		t.Error("Expected non-zero cost estimate")
	}
}
