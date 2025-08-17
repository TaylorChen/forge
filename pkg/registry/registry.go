package registry

import "context"

// ServiceRegistrar defines minimal service register/unregister contract.
type ServiceRegistrar interface {
	Register(ctx context.Context, name, addr string, meta map[string]string) error
	Deregister(ctx context.Context, name, addr string) error
}

// NoopRegistry is a default no-op implementation for single instance or when discovery is not needed.
type NoopRegistry struct{}

func (NoopRegistry) Register(ctx context.Context, name, addr string, meta map[string]string) error {
	return nil
}
func (NoopRegistry) Deregister(ctx context.Context, name, addr string) error { return nil }
