package httpx

import (
	"net/http"
)

// CORSMiddleware for native httpx. When using native router, this will be included via Use().
func CORSMiddleware() HandlerFunc {
	return func(c *Context) {
		c.w.Header().Set("Access-Control-Allow-Origin", "*")
		c.w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Requested-With")
		c.w.Header().Set("Access-Control-Expose-Headers", "Content-Length, Content-Type")
		c.w.Header().Set("Access-Control-Allow-Credentials", "true")
		if c.r.Method == http.MethodOptions {
			c.w.WriteHeader(http.StatusNoContent)
			return
		}
	}
}
