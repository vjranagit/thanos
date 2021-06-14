package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/vjranagit/thanos/pkg/operator"
)

func newOperatorCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "operator",
		Short: "Manage Thanos deployment",
		Long:  "Deploy and manage Thanos components using HCL configuration",
	}

	cmd.AddCommand(newOperatorPlanCmd())
	cmd.AddCommand(newOperatorApplyCmd())
	cmd.AddCommand(newOperatorDestroyCmd())
	cmd.AddCommand(newOperatorStatusCmd())

	return cmd
}

func newOperatorPlanCmd() *cobra.Command {
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "plan",
		Short: "Show deployment plan",
		Long:  "Show what resources would be created/updated/deleted",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			cfg, err := operator.LoadConfig(cfgFile)
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}

			planner := operator.NewPlanner(cfg, verbose)
			plan, err := planner.Plan(ctx)
			if err != nil {
				return fmt.Errorf("create plan: %w", err)
			}

			return plan.Print()
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", true, "dry run mode")

	return cmd
}

func newOperatorApplyCmd() *cobra.Command {
	var autoApprove bool

	cmd := &cobra.Command{
		Use:   "apply",
		Short: "Apply Thanos deployment",
		Long:  "Deploy or update Thanos components based on HCL configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			cfg, err := operator.LoadConfig(cfgFile)
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}

			deployer := operator.NewDeployer(cfg, verbose)
			return deployer.Apply(ctx, autoApprove)
		},
	}

	cmd.Flags().BoolVar(&autoApprove, "auto-approve", false, "skip confirmation prompt")

	return cmd
}

func newOperatorDestroyCmd() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "destroy",
		Short: "Destroy Thanos deployment",
		Long:  "Remove all Thanos components",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			cfg, err := operator.LoadConfig(cfgFile)
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}

			deployer := operator.NewDeployer(cfg, verbose)
			return deployer.Destroy(ctx, force)
		},
	}

	cmd.Flags().BoolVar(&force, "force", false, "skip confirmation")

	return cmd
}

func newOperatorStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show deployment status",
		Long:  "Display current state of Thanos deployment",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			cfg, err := operator.LoadConfig(cfgFile)
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}

			checker := operator.NewStatusChecker(cfg)
			return checker.Check(ctx)
		},
	}
}
