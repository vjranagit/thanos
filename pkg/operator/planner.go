package operator

import (
	"context"
	"fmt"

	"github.com/vjranagit/thanos/pkg/operator/manifests"
)

// Resource represents a Kubernetes resource
type Resource = manifests.Resource

// Planner creates deployment plans
type Planner struct {
	config  *Config
	verbose bool
}

// NewPlanner creates a new planner
func NewPlanner(cfg *Config, verbose bool) *Planner {
	return &Planner{
		config:  cfg,
		verbose: verbose,
	}
}

// Plan generates a deployment plan
func (p *Planner) Plan(ctx context.Context) (*Plan, error) {
	if err := p.config.Validate(); err != nil {
		return nil, fmt.Errorf("config validation: %w", err)
	}

	plan := &Plan{
		ToCreate: make([]Resource, 0),
		ToUpdate: make([]Resource, 0),
		ToDelete: make([]Resource, 0),
	}

	for _, thanos := range p.config.Thanos {
		// Generate manifests for each component
		if thanos.Query != nil {
			resources, err := manifests.GenerateQuery(&thanos)
			if err != nil {
				return nil, fmt.Errorf("generate query manifests: %w", err)
			}
			plan.ToCreate = append(plan.ToCreate, resources...)
		}

		if thanos.Store != nil {
			resources, err := manifests.GenerateStore(&thanos)
			if err != nil {
				return nil, fmt.Errorf("generate store manifests: %w", err)
			}
			plan.ToCreate = append(plan.ToCreate, resources...)
		}

		if thanos.Rule != nil {
			resources, err := manifests.GenerateRule(&thanos)
			if err != nil {
				return nil, fmt.Errorf("generate rule manifests: %w", err)
			}
			plan.ToCreate = append(plan.ToCreate, resources...)
		}

		if thanos.Frontend != nil {
			resources, err := manifests.GenerateFrontend(&thanos)
			if err != nil {
				return nil, fmt.Errorf("generate frontend manifests: %w", err)
			}
			plan.ToCreate = append(plan.ToCreate, resources...)
		}
	}

	return plan, nil
}

// Plan represents a deployment plan
type Plan struct {
	ToCreate []Resource
	ToUpdate []Resource
	ToDelete []Resource
}

// Print prints the plan to stdout
func (p *Plan) Print() error {
	fmt.Println("Deployment Plan:")
	fmt.Println()

	if len(p.ToCreate) > 0 {
		fmt.Printf("Resources to CREATE: %d\n", len(p.ToCreate))
		for _, r := range p.ToCreate {
			fmt.Printf("  + %s/%s (%s)\n", r.Namespace, r.Name, r.Kind)
		}
		fmt.Println()
	}

	if len(p.ToUpdate) > 0 {
		fmt.Printf("Resources to UPDATE: %d\n", len(p.ToUpdate))
		for _, r := range p.ToUpdate {
			fmt.Printf("  ~ %s/%s (%s)\n", r.Namespace, r.Name, r.Kind)
		}
		fmt.Println()
	}

	if len(p.ToDelete) > 0 {
		fmt.Printf("Resources to DELETE: %d\n", len(p.ToDelete))
		for _, r := range p.ToDelete {
			fmt.Printf("  - %s/%s (%s)\n", r.Namespace, r.Name, r.Kind)
		}
		fmt.Println()
	}

	if len(p.ToCreate) == 0 && len(p.ToUpdate) == 0 && len(p.ToDelete) == 0 {
		fmt.Println("No changes required.")
	}

	return nil
}
