package config

import (
	"fmt"
	"os"
	"runtime"

	"github.com/spf13/viper"
	"github.com/ultimate-recon/usr/internal/environment"
)

// Config holds the application configuration
type Config struct {
	// Environment detection
	Environment *environment.Environment

	// General settings
	General GeneralConfig `mapstructure:"general"`

	// DNS settings
	DNS DNSConfig `mapstructure:"dns"`

	// AI settings (Ollama)
	AI AIConfig `mapstructure:"ai"`

	// Output settings
	Output OutputConfig `mapstructure:"output"`

	// Rate limiting
	RateLimit RateLimitConfig `mapstructure:"rate_limit"`

	// Threading
	Threads ThreadsConfig `mapstructure:"threads"`
}

// GeneralConfig holds general application settings
type GeneralConfig struct {
	Verbose    bool   `mapstructure:"verbose"`
	Quiet      bool   `mapstructure:"quiet"`
	ConfigFile string `mapstructure:"config_file"`
}

// DNSConfig holds DNS-related settings
type DNSConfig struct {
	Resolvers      []string `mapstructure:"resolvers"`
	Timeout        int      `mapstructure:"timeout"` // seconds
	Retries        int      `mapstructure:"retries"`
	WildcardCheck  bool     `mapstructure:"wildcard_check"`
	RecursiveDepth int      `mapstructure:"recursive_depth"`
}

// AIConfig holds AI (Ollama) settings
type AIConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	Endpoint   string `mapstructure:"endpoint"`
	Model      string `mapstructure:"model"`
	Timeout    int    `mapstructure:"timeout"` // seconds
	MaxTokens  int    `mapstructure:"max_tokens"`
	Temperature float64 `mapstructure:"temperature"`
}

// OutputConfig holds output format settings
type OutputConfig struct {
	Format      []string `mapstructure:"format"` // json, csv, html, nuclei, burp
	OutputDir   string   `mapstructure:"output_dir"`
	Filename    string   `mapstructure:"filename"`
	Deduplicate bool     `mapstructure:"deduplicate"`
}

// RateLimitConfig holds rate limiting settings
type RateLimitConfig struct {
	Enabled  bool `mapstructure:"enabled"`
	Requests int  `mapstructure:"requests"` // per second
	Burst    int  `mapstructure:"burst"`
}

// ThreadsConfig holds threading/concurrency settings
type ThreadsConfig struct {
	DNSWorkers    int `mapstructure:"dns_workers"`
	HTTPWorkers   int `mapstructure:"http_workers"`
	EnumWorkers   int `mapstructure:"enum_workers"`
	MaxConcurrent int `mapstructure:"max_concurrent"`
}

// Load reads and parses the configuration file with validation
func Load() (*Config, error) {
	// Set defaults
	setDefaults()

	// Bind environment variables
	viper.SetEnvPrefix("USR")
	viper.AutomaticEnv()

	// Set config file name and paths
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("$HOME/.usr")
	viper.AddConfigPath("/etc/usr")

	// Read config file (optional)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
		// Config file not found is OK, we'll use defaults
	}

	// Create config struct
	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	// Validate and enforce hard caps
	validateAndCapConfig(&cfg)

	// Initialize environment detection
	cfg.Environment = environment.Detect()

	return &cfg, nil
}

// validateAndCapConfig validates configuration and enforces hard caps
func validateAndCapConfig(cfg *Config) {
	// Hard cap: DNS timeout max 30 seconds
	if cfg.DNS.Timeout > 30 {
		cfg.DNS.Timeout = 30
	}
	if cfg.DNS.Timeout < 1 {
		cfg.DNS.Timeout = 1
	}

	// Hard cap: DNS retries max 5
	if cfg.DNS.Retries > 5 {
		cfg.DNS.Retries = 5
	}
	if cfg.DNS.Retries < 1 {
		cfg.DNS.Retries = 1
	}

	// Hard cap: Recursive depth max 3
	if cfg.DNS.RecursiveDepth > 3 {
		cfg.DNS.RecursiveDepth = 3
	}
	if cfg.DNS.RecursiveDepth < 0 {
		cfg.DNS.RecursiveDepth = 0
	}

	// Hard cap: Rate limit max 1000 req/s
	if cfg.RateLimit.Requests > 1000 {
		cfg.RateLimit.Requests = 1000
	}
	if cfg.RateLimit.Requests < 1 {
		cfg.RateLimit.Requests = 1
	}

	// Hard cap: Burst max 100
	if cfg.RateLimit.Burst > 100 {
		cfg.RateLimit.Burst = 100
	}
	if cfg.RateLimit.Burst < 1 {
		cfg.RateLimit.Burst = 1
	}

	// Hard cap: Thread limits
	if cfg.Threads.DNSWorkers > 100 {
		cfg.Threads.DNSWorkers = 100
	}
	if cfg.Threads.HTTPWorkers > 50 {
		cfg.Threads.HTTPWorkers = 50
	}
	if cfg.Threads.EnumWorkers > 200 {
		cfg.Threads.EnumWorkers = 200
	}
	if cfg.Threads.MaxConcurrent > 500 {
		cfg.Threads.MaxConcurrent = 500
	}

	// Hard cap: AI timeout max 120 seconds
	if cfg.AI.Timeout > 120 {
		cfg.AI.Timeout = 120
	}

	// Hard cap: AI max tokens max 2000
	if cfg.AI.MaxTokens > 2000 {
		cfg.AI.MaxTokens = 2000
	}
}

// setDefaults sets default configuration values (bug bounty safe defaults)
func setDefaults() {
	// General - safe defaults
	viper.SetDefault("general.verbose", false)
	viper.SetDefault("general.quiet", false)

	// DNS - safe defaults with multiple resolvers
	viper.SetDefault("dns.resolvers", []string{
		"8.8.8.8",
		"8.8.4.4",
		"1.1.1.1",
		"1.0.0.1",
		"208.67.222.222",
		"208.67.220.220",
	})
	viper.SetDefault("dns.timeout", 5) // 5 seconds - reasonable timeout
	viper.SetDefault("dns.retries", 3) // 3 retries with backoff
	viper.SetDefault("dns.wildcard_check", true) // Always check wildcards
	viper.SetDefault("dns.recursive_depth", 2) // Limit recursion depth (safety)

	// AI (Ollama) - disabled by default for safety
	viper.SetDefault("ai.enabled", false) // Disabled by default - must be explicitly enabled
	viper.SetDefault("ai.endpoint", "http://localhost:11434")
	viper.SetDefault("ai.model", "mistral")
	viper.SetDefault("ai.timeout", 30)
	viper.SetDefault("ai.max_tokens", 500)
	viper.SetDefault("ai.temperature", 0.7)

	// Output - safe defaults
	viper.SetDefault("output.format", []string{"json"}) // JSON by default
	viper.SetDefault("output.output_dir", ".")
	viper.SetDefault("output.deduplicate", true) // Always deduplicate

	// Rate limiting - conservative defaults for bug bounty safety
	viper.SetDefault("rate_limit.enabled", true)
	viper.SetDefault("rate_limit.requests", 50) // Reduced from 100 for safety
	viper.SetDefault("rate_limit.burst", 5) // Reduced from 10 for safety

	// Threads - conservative defaults with hard caps
	numCPU := runtime.NumCPU()
	if numCPU == 0 {
		numCPU = 4 // Fallback
	}
	
	// Calculate defaults
	dnsWorkers := numCPU * 2
	httpWorkers := numCPU
	enumWorkers := numCPU * 2
	maxConcurrent := numCPU * 5
	
	// Hard caps for safety
	if dnsWorkers > 50 {
		dnsWorkers = 50
	}
	if httpWorkers > 30 {
		httpWorkers = 30
	}
	if enumWorkers > 100 {
		enumWorkers = 100
	}
	if maxConcurrent > 200 {
		maxConcurrent = 200
	}
	
	viper.SetDefault("threads.dns_workers", dnsWorkers)
	viper.SetDefault("threads.http_workers", httpWorkers)
	viper.SetDefault("threads.enum_workers", enumWorkers)
	viper.SetDefault("threads.max_concurrent", maxConcurrent)
}

// Save writes the current configuration to a file
func (c *Config) Save(path string) error {
	viper.SetConfigFile(path)
	return viper.WriteConfig()
}
