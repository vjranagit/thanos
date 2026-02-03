package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/vjranagit/thanos/pkg/operator"
	"github.com/vjranagit/thanos/pkg/validator"
)

func newValidateCmd() *cobra.Command {
	var configFile string

	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate configuration with best practices",
		Long: `Validate configuration file and check for:
- Security best practices
- Resource limits and estimations  
- High availability setup
- Production readiness
- Cost estimation`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := operator.LoadConfig(configFile)
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}

			v := validator.NewValidator(cfg)
			report, err := v.Validate()
			if err != nil {
				return fmt.Errorf("validation failed: %w", err)
			}

			report.Print()

			if report.Errors > 0 {
				return fmt.Errorf("validation failed with %d errors", report.Errors)
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&configFile, "config", "c", "thanos.hcl", "Configuration file")

	return cmd
}
