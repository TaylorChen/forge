package registry

import (
	"context"
	"testing"
)

func TestNoopRegistry(t *testing.T) {
	var r NoopRegistry
	if err := r.Register(context.Background(), "svc", ":0", map[string]string{"env": "dev"}); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := r.Deregister(context.Background(), "svc", ":0"); err != nil {
		t.Fatalf("deregister: %v", err)
	}
}
