package registry

// ServiceDiscovery defines a lightweight interface to discover service instances.
type ServiceDiscovery interface {
	// List returns all reachable endpoints in host:port form.
	List(service string) ([]string, error)
}
