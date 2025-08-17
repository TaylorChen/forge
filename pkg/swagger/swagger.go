package swagger

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/TaylorChen/forge/pkg/httpx"
)

var (
	cachedDoc string
)

func readFirst(paths ...string) (string, bool) {
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err == nil {
			return string(b), true
		}
	}
	return "", false
}

func findDoc(openapiJSONPath string) string {
	p := strings.TrimSpace(openapiJSONPath)
	if strings.HasPrefix(p, "{") {
		return p
	}
	// absolute
	if filepath.IsAbs(p) {
		if s, ok := readFirst(p); ok {
			return s
		}
	} else {
		// relative to cwd, and walk up a few levels
		cwd, _ := os.Getwd()
		candidates := []string{filepath.Join(cwd, p)}
		cur := cwd
		for i := 0; i < 5; i++ {
			cur = filepath.Dir(cur)
			candidates = append(candidates, filepath.Join(cur, p))
		}
		if s, ok := readFirst(candidates...); ok {
			return s
		}
	}
	// relative to exe dir, and walk up
	if exe, err := os.Executable(); err == nil {
		base := filepath.Dir(exe)
		candidates := []string{filepath.Join(base, openapiJSONPath)}
		cur := base
		for i := 0; i < 5; i++ {
			cur = filepath.Dir(cur)
			candidates = append(candidates, filepath.Join(cur, openapiJSONPath))
		}
		if s, ok := readFirst(candidates...); ok {
			return s
		}
	}
	return ""
}

// MountFile serves a lightweight Swagger UI at /swagger and the given OpenAPI JSON at /swagger/doc.json.
// The UI assets are loaded from a public CDN to keep the framework lightweight.
func MountFile(r httpx.Router, openapiJSONPath string) {
	if r == nil {
		return
	}
	// HTML page using swagger-ui-dist from unpkg CDN
	const html = `<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8" />
  <title>Swagger UI</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
  <style>html, body { margin:0; padding:0; } #swagger-ui { box-sizing: border-box; }</style>
  <link rel="icon" href="data:,">
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <meta http-equiv="X-UA-Compatible" content="IE=edge" />
  <script>window.__DOC_URL__='/swagger/doc.json'</script>
  </head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js" crossorigin></script>
  <script>
    window.onload = () => {
      window.ui = SwaggerUIBundle({
        url: window.__DOC_URL__,
        dom_id: '#swagger-ui',
        deepLinking: true,
        presets: [SwaggerUIBundle.presets.apis, SwaggerUIBundle.SwaggerUIStandalonePreset],
        layout: 'BaseLayout'
      });
    };
  </script>
</body>
</html>`

	r.GET("/swagger", func(c *httpx.Context) {
		w := c.ResponseWriter()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, html)
	})
	r.GET("/swagger/", func(c *httpx.Context) {
		// redirect to /swagger (no trailing slash) for consistency
		http.Redirect(c.ResponseWriter(), c.Request(), "/swagger", http.StatusFound)
	})
	r.GET("/swagger/index.html", func(c *httpx.Context) {
		w := c.ResponseWriter()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, html)
	})
	r.GET("/swagger/doc.json", func(c *httpx.Context) {
		if cachedDoc == "" {
			cachedDoc = findDoc(openapiJSONPath)
		}
		w := c.ResponseWriter()
		if cachedDoc == "" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"code":1,"msg":"openapi not found"}`)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = io.WriteString(w, cachedDoc)
	})
}

// MountSwaggo can be enabled by importing github.com/swaggo/http-swagger and github.com/swaggo/files
// in application go.mod and calling this function. It adapts their net/http handler to httpx.
// Example:
//
//	h := httpSwagger.Handler(httpSwagger.URL("/swagger/doc.json"))
//	swagger.MountSwaggo(app.Server.Router(), h)
func MountSwaggo(r httpx.Router, h http.Handler) {
	if r == nil || h == nil {
		return
	}
	r.GET("/swagger", httpx.WrapHTTPHandler(h))
	r.GET("/swagger/", httpx.WrapHTTPHandler(h))
	r.GET("/swagger/index.html", httpx.WrapHTTPHandler(h))
}

// MountSwaggoDoc mounts the JSON provider for http-swagger, using the provided function that returns the OpenAPI JSON string (e.g., docs.ReadDoc).
func MountSwaggoDoc(r httpx.Router, readDoc func() string) {
	if r == nil || readDoc == nil {
		return
	}
	r.GET("/swagger/doc.json", func(c *httpx.Context) {
		w := c.ResponseWriter()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = io.WriteString(w, readDoc())
	})
}
