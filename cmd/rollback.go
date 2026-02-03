package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/vjranagit/thanos/pkg/state"
)

func newRollbackCmd() *cobra.Command {
	var dbPath string
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "rollback <deployment-id>",
		Short: "Rollback to a previous deployment",
		Long: `Rollback to a previous successful deployment by ID.

Use 'thanos-ctl history' to see deployment IDs.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			targetID, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid deployment ID: %w", err)
			}

			store, err := state.NewStore(dbPath)
			if err != nil {
				return fmt.Errorf("open state database: %w", err)
			}
			defer store.Close()

			// Get target deployment
			target, err := store.GetDeployment(targetID)
			if err != nil {
				return fmt.Errorf("get deployment: %w", err)
			}

			// Get current deployment
			current, err := store.GetCurrentDeployment()
			if err != nil {
				return fmt.Errorf("get current deployment: %w", err)
			}

			fmt.Println("╔══════════════════════════════════════════════════════════╗")
			fmt.Println("║                  ROLLBACK PLAN                           ║")
			fmt.Println("╚══════════════════════════════════════════════════════════╝")
			fmt.Println()

			if current != nil {
				fmt.Printf("Current Deployment:  #%d (hash: %s)\n", current.ID, current.ConfigHash[:8])
			} else {
				fmt.Println("Current Deployment:  None")
			}
			fmt.Printf("Target Deployment:   #%d (hash: %s)\n", target.ID, target.ConfigHash[:8])
			fmt.Printf("Deployed At:         %s\n", target.Timestamp.Format("2006-01-02 15:04:05"))
			fmt.Printf("User:                %s\n", target.User)
			fmt.Println()

			if dryRun {
				fmt.Println("🔍 DRY RUN MODE - No changes will be made")
				fmt.Println()
				fmt.Println("Would rollback to deployment #", targetID)
				return nil
			}

			// Perform rollback
			if err := store.Rollback(targetID); err != nil {
				return fmt.Errorf("rollback failed: %w", err)
			}

			fmt.Println("✅ Rollback successful!")
			fmt.Println()
			fmt.Println("Next steps:")
			fmt.Println("  1. Run 'thanos-ctl operator apply' to apply the rolled-back configuration")
			fmt.Println("  2. Verify components are running correctly")

			return nil
		},
	}

	cmd.Flags().StringVar(&dbPath, "db", "thanos-state.db", "State database path")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show what would happen without making changes")

	return cmd
}
