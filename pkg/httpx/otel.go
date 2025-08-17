package httpx

import (
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// WrapWithOtel wraps an http.Handler with OpenTelemetry instrumentation.
func WrapWithOtel(h http.Handler, name string) http.Handler { return otelhttp.NewHandler(h, name) }
