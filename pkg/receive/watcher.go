package receive

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Watcher watches for hashring changes
type Watcher struct {
	config  *Config
	options WatcherOptions
	logger  *slog.Logger
	metrics *metrics
}

// NewWatcher creates a new watcher
func NewWatcher(cfg *Config, opts WatcherOptions) *Watcher {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	if opts.Verbose {
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		}))
	}

	return &Watcher{
		config:  cfg,
		options: opts,
		logger:  logger,
		metrics: newMetrics(),
	}
}

// Run runs the watcher
func (w *Watcher) Run(ctx context.Context) error {
	w.logger.Info("starting hashring watcher",
		"hashrings", len(w.config.Hashrings),
		"interval", w.options.Interval,
	)

	// Start metrics server
	go w.serveMetrics()

	// Parse interval
	interval, err := time.ParseDuration(w.options.Interval)
	if err != nil {
		return fmt.Errorf("parse interval: %w", err)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Initial reconciliation
	if err := w.reconcile(ctx); err != nil {
		w.logger.Error("initial reconciliation failed", "error", err)
	}

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("shutting down watcher")
			return nil
		case <-ticker.C:
			if err := w.reconcile(ctx); err != nil {
				w.logger.Error("reconciliation failed", "error", err)
				w.metrics.reconcileErrors.Inc()
			}
		}
	}
}

func (w *Watcher) reconcile(ctx context.Context) error {
	w.logger.Debug("starting reconciliation")
	start := time.Now()

	for _, hr := range w.config.Hashrings {
		w.logger.Debug("reconciling hashring",
			"name", hr.Name,
			"tenants", hr.Tenants,
		)

		// In real implementation: discover pods, generate config, update ConfigMap
		w.metrics.hashringEndpoints.WithLabelValues(hr.Name).Set(2)
	}

	w.metrics.reconcileDuration.Observe(time.Since(start).Seconds())
	w.metrics.reconcileTotal.Inc()

	w.logger.Debug("reconciliation complete", "duration", time.Since(start))
	return nil
}

func (w *Watcher) serveMetrics() {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())

	srv := &http.Server{
		Addr:    w.options.MetricsAddr,
		Handler: mux,
	}

	w.logger.Info("starting metrics server", "addr", w.options.MetricsAddr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		w.logger.Error("metrics server failed", "error", err)
	}
}

// metrics holds Prometheus metrics
type metrics struct {
	reconcileTotal    prometheus.Counter
	reconcileErrors   prometheus.Counter
	reconcileDuration prometheus.Histogram
	hashringEndpoints *prometheus.GaugeVec
}

func newMetrics() *metrics {
	m := &metrics{
		reconcileTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "thanos_receive_controller_reconcile_total",
			Help: "Total number of reconciliations",
		}),
		reconcileErrors: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "thanos_receive_controller_reconcile_errors_total",
			Help: "Total number of reconciliation errors",
		}),
		reconcileDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "thanos_receive_controller_reconcile_duration_seconds",
			Help:    "Duration of reconciliations",
			Buckets: prometheus.DefBuckets,
		}),
		hashringEndpoints: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "thanos_receive_controller_hashring_endpoints",
			Help: "Number of endpoints in each hashring",
		}, []string{"hashring"}),
	}

	prometheus.MustRegister(m.reconcileTotal)
	prometheus.MustRegister(m.reconcileErrors)
	prometheus.MustRegister(m.reconcileDuration)
	prometheus.MustRegister(m.hashringEndpoints)

	return m
}
