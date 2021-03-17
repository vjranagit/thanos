package config

// ThanosConfig represents the complete Thanos deployment configuration
type ThanosConfig struct {
	Name      string         `hcl:"name,label"`
	Namespace string         `hcl:"namespace"`
	Query     *QueryConfig   `hcl:"query,block"`
	Store     *StoreConfig   `hcl:"store_gateway,block"`
	Rule      *RuleConfig    `hcl:"rule,block"`
	Frontend  *FrontendConfig `hcl:"query_frontend,block"`
	Receive   *ReceiveConfig  `hcl:"receive,block"`
}

// QueryConfig represents Thanos Query configuration
type QueryConfig struct {
	Replicas    int      `hcl:"replicas"`
	HTTPAddress string   `hcl:"http_address"`
	GRPCAddress string   `hcl:"grpc_address"`
	LogLevel    string   `hcl:"log_level,optional"`
	Stores      []string `hcl:"stores"`
	Image       string   `hcl:"image,optional"`
}

// StoreConfig represents Thanos Store Gateway configuration
type StoreConfig struct {
	Replicas     int              `hcl:"replicas"`
	HTTPAddress  string           `hcl:"http_address"`
	GRPCAddress  string           `hcl:"grpc_address"`
	DataDir      string           `hcl:"data_dir"`
	ObjectStore  *ObjectStoreConfig `hcl:"object_store,block"`
	Image        string           `hcl:"image,optional"`
}

// RuleConfig represents Thanos Rule configuration
type RuleConfig struct {
	Replicas    int      `hcl:"replicas"`
	HTTPAddress string   `hcl:"http_address"`
	GRPCAddress string   `hcl:"grpc_address"`
	DataDir     string   `hcl:"data_dir"`
	RuleFiles   []string `hcl:"rule_files"`
	QueryURL    string   `hcl:"query_url"`
	Image       string   `hcl:"image,optional"`
}

// FrontendConfig represents Thanos Query Frontend configuration
type FrontendConfig struct {
	Replicas    int    `hcl:"replicas"`
	HTTPAddress string `hcl:"http_address"`
	QueryURL    string `hcl:"query_url"`
	Image       string `hcl:"image,optional"`
}

// ReceiveConfig represents Thanos Receive configuration
type ReceiveConfig struct {
	Hashrings         []string `hcl:"hashrings"`
	ReplicationFactor int      `hcl:"replication_factor,optional"`
	Image             string   `hcl:"image,optional"`
}

// ObjectStoreConfig represents object storage configuration
type ObjectStoreConfig struct {
	Type   string            `hcl:"type"`
	Config map[string]string `hcl:"config"`
}

// HashringConfig represents receive hashring configuration
type HashringConfig struct {
	Name      string             `hcl:"name,label"`
	Tenants   []string           `hcl:"tenants"`
	Endpoints *EndpointsConfig   `hcl:"endpoints,block"`
	Scaling   *ScalingConfig     `hcl:"scaling,block"`
	AZ        *AZConfig          `hcl:"availability_zones,block"`
}

// EndpointsConfig represents hashring endpoint discovery
type EndpointsConfig struct {
	AutoDiscover  bool     `hcl:"auto_discover,optional"`
	LabelSelector string   `hcl:"label_selector,optional"`
	Namespace     string   `hcl:"namespace,optional"`
	Port          int      `hcl:"port"`
	Static        []string `hcl:"static,optional"`
}

// ScalingConfig represents scaling behavior
type ScalingConfig struct {
	OnlyReadyReplicas bool   `hcl:"only_ready_replicas,optional"`
	DynamicScaling    bool   `hcl:"dynamic_scaling,optional"`
	ScaleTimeout      string `hcl:"scale_timeout,optional"`
}

// AZConfig represents availability zone configuration
type AZConfig struct {
	Enabled    bool   `hcl:"enabled"`
	Annotation string `hcl:"annotation,optional"`
}
