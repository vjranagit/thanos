package receive

import (
	"fmt"
	"os"

	"github.com/hashicorp/hcl/v2/hclsimple"
	"github.com/vjranagit/thanos/pkg/config"
)

// Config wraps hashring configuration
type Config struct {
	Hashrings []config.HashringConfig `hcl:"hashring,block"`
}

// LoadConfig loads hashring configuration from HCL
func LoadConfig(path string) (*Config, error) {
	if path == "" {
		path = "hashrings.hcl"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := hclsimple.Decode(path, data, nil, &cfg); err != nil {
		return nil, fmt.Errorf("parse HCL: %w", err)
	}

	return &cfg, nil
}

// WatcherOptions configures the hashring watcher
type WatcherOptions struct {
	OnlyReadyReplicas bool
	DynamicScaling    bool
	AnnotateOnChange  bool
	AzAwareHashring   bool
	AzAnnotationKey   string
	Interval          string
	MetricsAddr       string
	Verbose           bool
}
