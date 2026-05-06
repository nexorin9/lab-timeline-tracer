package config

import (
	"os"
	"testing"
)

func TestLoadDefaultConfig(t *testing.T) {
	// Test loading with non-existent file returns default values
	cfg, err := Load("non-existent-file.yaml")
	if err != nil {
		t.Errorf("expected no error for non-existent file, got: %v", err)
	}

	if cfg.DatabasePath != "lab-tracer.db" {
		t.Errorf("expected default DatabasePath 'lab-tracer.db', got: %s", cfg.DatabasePath)
	}

	if cfg.APIPort != "8080" {
		t.Errorf("expected default APIPort '8080', got: %s", cfg.APIPort)
	}

	if cfg.LogLevel != "info" {
		t.Errorf("expected default LogLevel 'info', got: %s", cfg.LogLevel)
	}
}

func TestLoadFromEnvVars(t *testing.T) {
	// Set environment variables
	os.Setenv("DATABASE_PATH", "test-db.db")
	os.Setenv("API_PORT", "9090")
	os.Setenv("LOG_LEVEL", "debug")
	defer func() {
		os.Unsetenv("DATABASE_PATH")
		os.Unsetenv("API_PORT")
		os.Unsetenv("LOG_LEVEL")
	}()

	// With non-existent file, should use env vars
	cfg, err := Load("non-existent-file.yaml")
	if err != nil {
		t.Errorf("expected no error, got: %v", err)
	}

	if cfg.DatabasePath != "test-db.db" {
		t.Errorf("expected DatabasePath 'test-db.db' from env, got: %s", cfg.DatabasePath)
	}

	if cfg.APIPort != "9090" {
		t.Errorf("expected APIPort '9090' from env, got: %s", cfg.APIPort)
	}

	if cfg.LogLevel != "debug" {
		t.Errorf("expected LogLevel 'debug' from env, got: %s", cfg.LogLevel)
	}
}

func TestGetEnv(t *testing.T) {
	// Test getEnv function behavior
	defaultVal := getEnv("NON_EXISTENT_VAR", "default")
	if defaultVal != "default" {
		t.Errorf("expected 'default' for non-existent var, got: %s", defaultVal)
	}

	// Test with existing var
	os.Setenv("TEST_VAR", "test_value")
	defer os.Unsetenv("TEST_VAR")

	val := getEnv("TEST_VAR", "default")
	if val != "test_value" {
		t.Errorf("expected 'test_value', got: %s", val)
	}
}