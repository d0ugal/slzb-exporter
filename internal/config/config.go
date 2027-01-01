package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/d0ugal/promexporter/config"
)

// Config represents the application configuration
type Config struct {
	config.BaseConfig

	SLZB SLZBConfig `yaml:"slzb"`
}

// SLZBConfig represents the SLZB device configuration
type SLZBConfig struct {
	APIURL   string        `yaml:"api_url"`
	Interval time.Duration `yaml:"interval"`
}

// LoadConfig loads configuration from environment variables with defaults
func LoadConfig() (*Config, error) {
	cfg := &Config{}

	// Load base configuration from environment
	baseConfig := &config.BaseConfig{}

	// Server configuration
	if host := os.Getenv("SLZB_EXPORTER_SERVER_HOST"); host != "" {
		baseConfig.Server.Host = host
	} else {
		baseConfig.Server.Host = "0.0.0.0"
	}

	baseConfig.Server.Port = 9110

	if portStr := os.Getenv("SLZB_EXPORTER_SERVER_PORT"); portStr != "" {
		port, err := strconv.Atoi(portStr)
		if err != nil || port < 1 || port > 65535 {
			return nil, fmt.Errorf("SLZB_EXPORTER_SERVER_PORT %q is not a port number", portStr)
		}

		baseConfig.Server.Port = port
	}

	// Logging configuration
	if level := os.Getenv("SLZB_EXPORTER_LOG_LEVEL"); level != "" {
		baseConfig.Logging.Level = level
	} else {
		baseConfig.Logging.Level = "info"
	}

	if format := os.Getenv("SLZB_EXPORTER_LOG_FORMAT"); format != "" {
		baseConfig.Logging.Format = format
	} else {
		baseConfig.Logging.Format = "json"
	}

	// Metrics configuration
	baseConfig.Metrics.Collection.DefaultInterval = config.Duration{}
	baseConfig.Metrics.Collection.DefaultIntervalSet = false

	cfg.BaseConfig = *baseConfig

	// Apply generic environment variables (TRACING_ENABLED, PROFILING_ENABLED, etc.)
	// These are handled by promexporter and are shared across all exporters
	if err := config.ApplyGenericEnvVars(&cfg.BaseConfig); err != nil {
		return nil, fmt.Errorf("failed to apply generic environment variables: %w", err)
	}

	// SLZB configuration
	if apiURL := os.Getenv("SLZB_EXPORTER_SLZB_API_URL"); apiURL != "" {
		cfg.SLZB.APIURL = apiURL
	} else {
		cfg.SLZB.APIURL = "http://slzb-device.local"
	}

	if parsed, err := url.Parse(cfg.SLZB.APIURL); err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("SLZB_EXPORTER_SLZB_API_URL must be an http:// or https:// address")
	}

	cfg.SLZB.Interval = 10 * time.Second

	if intervalStr := os.Getenv("SLZB_EXPORTER_METRICS_DEFAULT_INTERVAL"); intervalStr != "" {
		interval, err := time.ParseDuration(intervalStr)
		if err != nil || interval <= 0 {
			return nil, fmt.Errorf("SLZB_EXPORTER_METRICS_DEFAULT_INTERVAL %q is not a positive duration such as 30s", intervalStr)
		}

		cfg.SLZB.Interval = interval
	}

	return cfg, nil
}
