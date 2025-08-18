package app

import (
	"os"
	"testing"

	"github.com/TaylorChen/forge/pkg/config"
)

func TestNewApp(t *testing.T) {
	// write a temp config file
	path := "test_config.yaml"
	_ = os.WriteFile(path, []byte("app_name: test\nhttp:\n  addr: ':0'\n"), 0o644)
	defer os.Remove(path)
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	a, err := New(cfg)
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	if a.Server == nil {
		t.Fatalf("server nil")
	}
}
