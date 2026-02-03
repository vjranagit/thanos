package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	cfgFile string
	verbose bool
)

func newRootCmd(version, commit, date string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "thanos-ctl",
		Short: "Thanos deployment and receive controller CLI",
		Long: `thanos-ctl is a unified CLI tool for managing Thanos deployments
and receive hashring configuration.

It combines operator-like deployment management with dynamic
receive controller capabilities in a single binary.`,
		Version: fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, date),
	}

	cmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "config file (default: thanos.hcl)")
	cmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")

	// Core commands
	cmd.AddCommand(newOperatorCmd())
	cmd.AddCommand(newReceiveCmd())
	
	// New feature commands
	cmd.AddCommand(newValidateCmd())
	cmd.AddCommand(newMetricsCmd())
	cmd.AddCommand(newHistoryCmd())
	cmd.AddCommand(newRollbackCmd())
	
	// Utility commands
	cmd.AddCommand(newVersionCmd(version, commit, date))

	return cmd
}

func Execute(version, commit, date string) error {
	return newRootCmd(version, commit, date).Execute()
}

func newVersionCmd(version, commit, date string) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("thanos-ctl version %s\n", version)
			fmt.Printf("  commit: %s\n", commit)
			fmt.Printf("  built: %s\n", date)
		},
	}
}
