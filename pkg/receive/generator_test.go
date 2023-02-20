package receive

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/vjranagit/thanos/pkg/config"
)

func TestGeneratorGenerate(t *testing.T) {
	cfg := &Config{
		Hashrings: []config.HashringConfig{
			{
				Name:    "default",
				Tenants: []string{"tenant-a", "tenant-b"},
				Endpoints: &config.EndpointsConfig{
					Static: []string{
						"receive-0:10901",
						"receive-1:10901",
					},
					Port: 10901,
				},
			},
		},
	}

	gen := NewGenerator(cfg, false)
	data, err := gen.Generate(context.Background())
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	var hashrings []HashringJSON
	if err := json.Unmarshal(data, &hashrings); err != nil {
		t.Fatalf("Invalid JSON: %v", err)
	}

	if len(hashrings) != 1 {
		t.Errorf("Expected 1 hashring, got %d", len(hashrings))
	}

	if hashrings[0].Hashring != "default" {
		t.Errorf("Expected hashring 'default', got %q", hashrings[0].Hashring)
	}

	if len(hashrings[0].Tenants) != 2 {
		t.Errorf("Expected 2 tenants, got %d", len(hashrings[0].Tenants))
	}
}

func TestValidatorValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				Hashrings: []config.HashringConfig{
					{
						Name:    "test",
						Tenants: []string{"tenant-a"},
						Endpoints: &config.EndpointsConfig{
							Static: []string{"endpoint:10901"},
							Port:   10901,
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "no hashrings",
			config: &Config{
				Hashrings: []config.HashringConfig{},
			},
			wantErr: true,
		},
		{
			name: "missing name",
			config: &Config{
				Hashrings: []config.HashringConfig{
					{
						Tenants: []string{"tenant-a"},
						Endpoints: &config.EndpointsConfig{
							Static: []string{"endpoint:10901"},
						},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "no tenants",
			config: &Config{
				Hashrings: []config.HashringConfig{
					{
						Name:    "test",
						Tenants: []string{},
						Endpoints: &config.EndpointsConfig{
							Static: []string{"endpoint:10901"},
						},
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := NewValidator(tt.config)
			err := v.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
