package cmd

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/vjranagit/thanos/pkg/metrics"
)

func newMetricsCmd() *cobra.Command {
	var addr string

	cmd := &cobra.Command{
		Use:   "metrics",
		Short: "Start metrics and dashboard server",
		Long: `Start HTTP server with:
- Prometheus metrics endpoint (/metrics)
- Web dashboard (/dashboard)
- JSON API (/api/status)

The dashboard provides real-time monitoring of deployments and component health.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			collector := metrics.NewCollector()

			// TODO: Load existing state and populate metrics

			fmt.Println("Starting Thanos CLI metrics server...")
			log.Fatal(collector.StartServer(addr))
			return nil
		},
	}

	cmd.Flags().StringVar(&addr, "addr", ":9090", "HTTP server address")

	return cmd
}
