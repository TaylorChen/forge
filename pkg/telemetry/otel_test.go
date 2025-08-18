package telemetry

import (
	"context"
	"testing"

	"github.com/TaylorChen/forge/pkg/config"
)

func TestInitDisabled(t *testing.T) {
	cfg := &config.AppConfig{}
	sd, err := Init(context.Background(), cfg)
	if err != nil {
		t.Fatalf("init: %v", err)
	}
	if sd == nil {
		t.Fatalf("shutdown nil")
	}
}
