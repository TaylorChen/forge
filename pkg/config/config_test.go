package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if cfg.AppName == "" {
		t.Errorf("AppName default empty")
	}
	if cfg.HTTP.Addr == "" {
		t.Errorf("HTTP.Addr default empty")
	}
	if cfg.Metrics.Path == "" {
		t.Errorf("Metrics.Path default empty")
	}
}
