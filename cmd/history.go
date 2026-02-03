package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/vjranagit/thanos/pkg/state"
)

func newHistoryCmd() *cobra.Command {
	var dbPath string
	var limit int
	var showStats bool

	cmd := &cobra.Command{
		Use:   "history",
		Short: "Show deployment history",
		Long:  `Display deployment history from the state database.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := state.NewStore(dbPath)
			if err != nil {
				return fmt.Errorf("open state database: %w", err)
			}
			defer store.Close()

			if showStats {
				stats, err := store.GetStats()
				if err != nil {
					return fmt.Errorf("get stats: %w", err)
				}

				fmt.Println("╔══════════════════════════════════════════════════╗")
				fmt.Println("║           DEPLOYMENT STATISTICS                  ║")
				fmt.Println("╚══════════════════════════════════════════════════╝")
				fmt.Println()
				fmt.Printf("Total Deployments:      %d\n", stats["total_deployments"])
				fmt.Printf("Successful:             %d\n", stats["successful_deployments"])
				fmt.Printf("Failed:                 %d\n", stats["failed_deployments"])
				fmt.Printf("Rollbacks:              %d\n", stats["rollbacks"])
				fmt.Println()
			}

			if err := store.PrintHistory(limit); err != nil {
				return fmt.Errorf("print history: %w", err)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&dbPath, "db", "thanos-state.db", "State database path")
	cmd.Flags().IntVar(&limit, "limit", 20, "Maximum number of records to show")
	cmd.Flags().BoolVar(&showStats, "stats", false, "Show deployment statistics")

	return cmd
}
