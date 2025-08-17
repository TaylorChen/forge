package consul

import (
	"context"
	"fmt"
	"net"

	consulapi "github.com/hashicorp/consul/api"
)

type Registry struct {
	client *consulapi.Client
}

func New(address string) (*Registry, error) {
	cfg := consulapi.DefaultConfig()
	if address != "" {
		cfg.Address = address
	}
	c, err := consulapi.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	return &Registry{client: c}, nil
}

func (r *Registry) Register(ctx context.Context, name, addr string, meta map[string]string) error {
	reg := &consulapi.AgentServiceRegistration{
		Name:    name,
		Address: "",
		Port:    0,
		Meta:    meta,
		Check: &consulapi.AgentServiceCheck{
			TTL:                            "30s",
			DeregisterCriticalServiceAfter: "1m",
		},
	}
	// addr expected format host:port
	host, port := hostPort(addr)
	reg.Address = host
	reg.Port = port
	if err := r.client.Agent().ServiceRegister(reg); err != nil {
		return err
	}
	return r.client.Agent().PassTTL("service:"+reg.ID, "ok")
}

func (r *Registry) Deregister(ctx context.Context, name, addr string) error {
	host, port := hostPort(addr)
	id := serviceID(name, host, port)
	return r.client.Agent().ServiceDeregister(id)
}

func hostPort(addr string) (string, int) {
	host, p, err := net.SplitHostPort(addr)
	if err != nil {
		return addr, 0
	}
	var port int
	_, _ = fmt.Sscanf(p, "%d", &port)
	return host, port
}

func serviceID(name, host string, port int) string {
	return fmt.Sprintf("%s-%s-%d", name, host, port)
}
