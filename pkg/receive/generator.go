package receive

import (
	"context"
	"encoding/json"
	"fmt"
)

// Generator generates hashring configuration
type Generator struct {
	config  *Config
	verbose bool
}

// NewGenerator creates a new generator
func NewGenerator(cfg *Config, verbose bool) *Generator {
	return &Generator{
		config:  cfg,
		verbose: verbose,
	}
}

// HashringJSON represents the JSON output format
type HashringJSON struct {
	Hashring  string   `json:"hashring"`
	Tenants   []string `json:"tenants"`
	Endpoints []string `json:"endpoints,omitempty"`
}

// Generate generates the hashring configuration JSON
func (g *Generator) Generate(ctx context.Context) ([]byte, error) {
	hashrings := make([]HashringJSON, 0, len(g.config.Hashrings))

	for _, hr := range g.config.Hashrings {
		h := HashringJSON{
			Hashring: hr.Name,
			Tenants:  hr.Tenants,
		}

		// Get endpoints
		if hr.Endpoints != nil {
			if hr.Endpoints.AutoDiscover {
				// Would discover from Kubernetes
				h.Endpoints = []string{"pod-0.svc:10901", "pod-1.svc:10901"}
			} else if len(hr.Endpoints.Static) > 0 {
				h.Endpoints = hr.Endpoints.Static
			}
		}

		hashrings = append(hashrings, h)
	}

	data, err := json.MarshalIndent(hashrings, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal JSON: %w", err)
	}

	return data, nil
}

// Validator validates hashring configuration
type Validator struct {
	config *Config
}

// NewValidator creates a new validator
func NewValidator(cfg *Config) *Validator {
	return &Validator{config: cfg}
}

// Validate validates the configuration
func (v *Validator) Validate() error {
	if len(v.config.Hashrings) == 0 {
		return fmt.Errorf("at least one hashring is required")
	}

	for i, hr := range v.config.Hashrings {
		if hr.Name == "" {
			return fmt.Errorf("hashring[%d]: name is required", i)
		}
		if len(hr.Tenants) == 0 {
			return fmt.Errorf("hashring[%d]: at least one tenant is required", i)
		}
		if hr.Endpoints == nil {
			return fmt.Errorf("hashring[%d]: endpoints block is required", i)
		}
		if !hr.Endpoints.AutoDiscover && len(hr.Endpoints.Static) == 0 {
			return fmt.Errorf("hashring[%d]: either auto_discover or static endpoints required", i)
		}
	}

	return nil
}
