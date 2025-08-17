package httpx

import (
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type RateLimitOptions struct {
	RequestsPerSecond float64
	Burst             int
	KeyByIP           bool
}

// RateLimitMiddleware provides simple token-bucket rate limiting.
// If KeyByIP is true, limit is applied per client IP; otherwise global.
func RateLimitMiddleware(opt RateLimitOptions) HandlerFunc {
	if opt.RequestsPerSecond <= 0 {
		opt.RequestsPerSecond = 10
	}
	if opt.Burst <= 0 {
		opt.Burst = 20
	}
	if !opt.KeyByIP {
		limiter := rate.NewLimiter(rate.Limit(opt.RequestsPerSecond), opt.Burst)
		return func(c *Context) {
			if !limiter.Allow() {
				c.ResponseWriter().WriteHeader(http.StatusTooManyRequests)
				return
			}
		}
	}
	var (
		mu      sync.Mutex
		clients = map[string]*rate.Limiter{}
	)
	cleanup := time.NewTicker(5 * time.Minute)
	go func() {
		for range cleanup.C {
			mu.Lock()
			for k := range clients {
				delete(clients, k)
			}
			mu.Unlock()
		}
	}()
	newLimiter := func() *rate.Limiter { return rate.NewLimiter(rate.Limit(opt.RequestsPerSecond), opt.Burst) }
	clientIP := func(r *http.Request) string {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			return r.RemoteAddr
		}
		return ip
	}
	return func(c *Context) {
		ip := clientIP(c.Request())
		mu.Lock()
		l, ok := clients[ip]
		if !ok {
			l = newLimiter()
			clients[ip] = l
		}
		mu.Unlock()
		if !l.Allow() {
			c.ResponseWriter().WriteHeader(http.StatusTooManyRequests)
			return
		}
	}
}
