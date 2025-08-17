package di

import "sync"

// Container is a minimal dependency injection container supporting manual registration and retrieval.
type Container struct {
	services map[string]interface{}
	mu       sync.RWMutex
}

func New() *Container {
	return &Container{services: make(map[string]interface{})}
}

func (c *Container) Register(name string, svc interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.services[name] = svc
}

func (c *Container) Get(name string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	svc, ok := c.services[name]
	return svc, ok
}
