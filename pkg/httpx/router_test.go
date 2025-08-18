package httpx

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNativeRouterBasic(t *testing.T) {
	srv := NewServer(Options{Addr: ":0", ReadTimeoutSec: 1, WriteTimeoutSec: 1})
	r := srv.Router()
	r.GET("/ping", func(c *Context) { c.JSON(200, map[string]string{"pong": "ok"}) })

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	srv.Srv.Handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("unexpected code: %d", rr.Code)
	}
	b, _ := io.ReadAll(rr.Body)
	if string(b) == "" {
		t.Fatalf("empty body")
	}
}
