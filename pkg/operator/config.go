package operator

import (
	"fmt"
	"os"

	"github.com/hashicorp/hcl/v2/hclsimple"
	"github.com/vjranagit/thanos/pkg/config"
)

// Config wraps the Thanos configuration
type Config struct {
	Thanos []config.ThanosConfig `hcl:"thanos,block"`
}

// LoadConfig loads Thanos configuration from HCL file
func LoadConfig(path string) (*Config, error) {
	if path == "" {
		path = "thanos.hcl"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var cfg Config
	if err := hclsimple.Decode(path, data, nil, &cfg); err != nil {
		return nil, fmt.Errorf("parse HCL: %w", err)
	}

	if len(cfg.Thanos) == 0 {
		return nil, fmt.Errorf("no thanos blocks defined in config")
	}

	return &cfg, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	for i, thanos := range c.Thanos {
		if thanos.Name == "" {
			return fmt.Errorf("thanos[%d]: name is required", i)
		}
		if thanos.Namespace == "" {
			return fmt.Errorf("thanos[%d]: namespace is required", i)
		}

		// Validate Query
		if thanos.Query != nil {
			if thanos.Query.Replicas < 1 {
				return fmt.Errorf("thanos[%d].query: replicas must be >= 1", i)
			}
			if len(thanos.Query.Stores) == 0 {
				return fmt.Errorf("thanos[%d].query: at least one store is required", i)
			}
		}

		// Validate Store
		if thanos.Store != nil {
			if thanos.Store.ObjectStore == nil {
				return fmt.Errorf("thanos[%d].store: object_store block is required", i)
			}
			if thanos.Store.ObjectStore.Type == "" {
				return fmt.Errorf("thanos[%d].store.object_store: type is required", i)
			}
		}

		// Validate Rule
		if thanos.Rule != nil {
			if thanos.Rule.QueryURL == "" {
				return fmt.Errorf("thanos[%d].rule: query_url is required", i)
			}
		}
	}

	return nil
}
