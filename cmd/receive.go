package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/vjranagit/thanos/pkg/receive"
)

func newReceiveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "receive",
		Short: "Manage Thanos receive hashrings",
		Long:  "Configure and manage receive component hashrings with dynamic pod discovery",
	}

	cmd.AddCommand(newReceiveConfigureCmd())
	cmd.AddCommand(newReceiveWatchCmd())
	cmd.AddCommand(newReceiveValidateCmd())

	return cmd
}

func newReceiveConfigureCmd() *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:   "configure",
		Short: "Generate hashring configuration",
		Long:  "Generate Thanos receive hashring configuration from HCL",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			cfg, err := receive.LoadConfig(cfgFile)
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}

			generator := receive.NewGenerator(cfg, verbose)
			hashringConfig, err := generator.Generate(ctx)
			if err != nil {
				return fmt.Errorf("generate config: %w", err)
			}

			if output != "" {
				return os.WriteFile(output, hashringConfig, 0644)
			}

			fmt.Println(string(hashringConfig))
			return nil
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "", "output file (default: stdout)")

	return cmd
}

func newReceiveWatchCmd() *cobra.Command {
	var (
		interval           string
		metricsAddr        string
		onlyReadyReplicas  bool
		dynamicScaling     bool
		annotateOnChange   bool
		azAwareHashring    bool
		azAnnotationKey    string
	)

	cmd := &cobra.Command{
		Use:   "watch",
		Short: "Watch for hashring changes",
		Long:  "Run as daemon to continuously update hashring configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			// Handle signals
			sigChan := make(chan os.Signal, 1)
			signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
			go func() {
				<-sigChan
				fmt.Println("\nShutting down...")
				cancel()
			}()

			cfg, err := receive.LoadConfig(cfgFile)
			if err != nil {
				return fmt.Errorf("load config: %w", err)
			}

			opts := receive.WatcherOptions{
				OnlyReadyReplicas: onlyReadyReplicas,
				DynamicScaling:    dynamicScaling,
				AnnotateOnChange:  annotateOnChange,
				AzAwareHashring:   azAwareHashring,
				AzAnnotationKey:   azAnnotationKey,
				Interval:          interval,
				MetricsAddr:       metricsAddr,
				Verbose:           verbose,
			}

			watcher := receive.NewWatcher(cfg, opts)
			return watcher.Run(ctx)
		},
	}

	cmd.Flags().StringVar(&interval, "interval", "30s", "reconciliation interval")
	cmd.Flags().StringVar(&metricsAddr, "metrics-addr", ":9090", "metrics server address")
	cmd.Flags().BoolVar(&onlyReadyReplicas, "only-ready-replicas", false, "only include ready pods")
	cmd.Flags().BoolVar(&dynamicScaling, "dynamic-scaling", false, "handle scale events")
	cmd.Flags().BoolVar(&annotateOnChange, "annotate-on-change", false, "annotate pods on config change")
	cmd.Flags().BoolVar(&azAwareHashring, "az-aware", false, "use availability zone aware hashring")
	cmd.Flags().StringVar(&azAnnotationKey, "az-annotation", "topology.kubernetes.io/zone", "AZ annotation key")

	return cmd
}

func newReceiveValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "Validate hashring configuration",
		Long:  "Validate HCL hashring configuration syntax and semantics",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := receive.LoadConfig(cfgFile)
			if err != nil {
				return fmt.Errorf("validation failed: %w", err)
			}

			validator := receive.NewValidator(cfg)
			if err := validator.Validate(); err != nil {
				return fmt.Errorf("validation failed: %w", err)
			}

			fmt.Println("✓ Configuration is valid")
			return nil
		},
	}
}
