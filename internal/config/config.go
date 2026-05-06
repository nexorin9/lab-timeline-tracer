package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds application configuration
type Config struct {
	DatabasePath  string            `yaml:"database_path"`
	APIPort       string            `yaml:"api_port"`
	LogLevel      string            `yaml:"log_level"`
	DetectionRules []DetectionRule  `yaml:"detection_rules"`
}

// DetectionRule holds anomaly detection rule configuration
type DetectionRule struct {
	Type       string `yaml:"type"`
	Threshold  string `yaml:"threshold"`
	Description string `yaml:"description"`
}

// Load loads configuration from file and environment
func Load(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		// Return default config if file doesn't exist
		return &Config{
			DatabasePath: getEnv("DATABASE_PATH", "lab-tracer.db"),
			APIPort:      getEnv("API_PORT", "8080"),
			LogLevel:     getEnv("LOG_LEVEL", "info"),
		}, nil
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Override with environment variables
	cfg.DatabasePath = getEnv("DATABASE_PATH", cfg.DatabasePath)
	cfg.APIPort = getEnv("API_PORT", cfg.APIPort)
	cfg.LogLevel = getEnv("LOG_LEVEL", cfg.LogLevel)

	return &cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}