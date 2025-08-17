package httpx

import (
	"encoding/json"
	"net/http"

	"go.uber.org/zap"

	"github.com/TaylorChen/forge/pkg/logx"
)

// RecoveryJSON recovers from panics and returns a standardized JSON body.
func RecoveryJSON() HandlerFunc {
	return func(c *Context) {
		defer func() {
			if rec := recover(); rec != nil {
				logx.L().Error("panic recovered", zap.Any("err", rec))
				c.w.Header().Set("Content-Type", "application/json; charset=utf-8")
				c.w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(c.w).Encode(map[string]interface{}{"code": 500, "message": "internal server error"})
			}
		}()
	}
}

// ErrorWrapper is a placeholder for native error wrapping (handlers should write errors explicitly).
func ErrorWrapper() HandlerFunc { return func(c *Context) {} }
