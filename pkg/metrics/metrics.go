package metrics

import (
	"github.com/TaylorChen/forge/pkg/httpx"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Mount attaches Prometheus metrics endpoint via httpx.Router.
func MountRouter(r httpx.Router, path string) {
	if r == nil || path == "" {
		return
	}
	// for gin, WrapH will be done by httpx.Context adaptation automatically
	r.GET(path, func(c *httpx.Context) {
		promhttp.Handler().ServeHTTP(c.ResponseWriter(), c.Request())
	})
}

// Backward compatible gin-based mount (no-op when not available). Deprecated.
func Mount(engine interface{}, path string) {
	switch e := engine.(type) {
	case interface{ GET(string, ...interface{}) }:
		// not used anymore
		_ = e
	default:
		// ignore
	}
}
