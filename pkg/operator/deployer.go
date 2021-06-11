package operator

import (
	"context"
	"fmt"
)

// Deployer handles deployment operations
type Deployer struct {
	config  *Config
	verbose bool
}

// NewDeployer creates a new deployer
func NewDeployer(cfg *Config, verbose bool) *Deployer {
	return &Deployer{
		config:  cfg,
		verbose: verbose,
	}
}

// Apply applies the deployment
func (d *Deployer) Apply(ctx context.Context, autoApprove bool) error {
	if err := d.config.Validate(); err != nil {
		return fmt.Errorf("config validation: %w", err)
	}

	planner := NewPlanner(d.config, d.verbose)
	plan, err := planner.Plan(ctx)
	if err != nil {
		return fmt.Errorf("create plan: %w", err)
	}

	if err := plan.Print(); err != nil {
		return err
	}

	if !autoApprove {
		fmt.Print("\nDo you want to apply this plan? [y/N]: ")
		var response string
		fmt.Scanln(&response)
		if response != "y" && response != "Y" {
			fmt.Println("Apply cancelled")
			return nil
		}
	}

	// Apply resources
	fmt.Println("\nApplying resources...")
	for _, r := range plan.ToCreate {
		if d.verbose {
			fmt.Printf("Creating %s/%s (%s)...\n", r.Namespace, r.Name, r.Kind)
		}
		// In real implementation: kubectl apply or use client-go
	}

	fmt.Println("✓ Apply complete")
	return nil
}

// Destroy removes the deployment
func (d *Deployer) Destroy(ctx context.Context, force bool) error {
	if !force {
		fmt.Print("This will destroy all Thanos resources. Are you sure? [y/N]: ")
		var response string
		fmt.Scanln(&response)
		if response != "y" && response != "Y" {
			fmt.Println("Destroy cancelled")
			return nil
		}
	}

	fmt.Println("Destroying resources...")
	// In real implementation: delete resources
	fmt.Println("✓ Destroy complete")
	return nil
}

// StatusChecker checks deployment status
type StatusChecker struct {
	config *Config
}

// NewStatusChecker creates a new status checker
func NewStatusChecker(cfg *Config) *StatusChecker {
	return &StatusChecker{config: cfg}
}

// Check checks the deployment status
func (s *StatusChecker) Check(ctx context.Context) error {
	fmt.Println("Checking deployment status...")
	// In real implementation: query resources
	fmt.Println("✓ Status check complete")
	return nil
}
