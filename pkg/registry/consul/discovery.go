package consul

import (
	"fmt"

	consulapi "github.com/hashicorp/consul/api"
)

type Discovery struct {
	client *consulapi.Client
}

func NewDiscovery(address string) (*Discovery, error) {
	cfg := consulapi.DefaultConfig()
	if address != "" {
		cfg.Address = address
	}
	c, err := consulapi.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	return &Discovery{client: c}, nil
}

func (d *Discovery) List(service string) ([]string, error) {
	entries, _, err := d.client.Health().Service(service, "", true, nil)
	if err != nil {
		return nil, err
	}
	addrs := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.Service == nil {
			continue
		}
		host := e.Service.Address
		if host == "" {
			host = e.Node.Address
		}
		addrs = append(addrs, host+":"+fmt.Sprintf("%d", e.Service.Port))
	}
	return addrs, nil
}
