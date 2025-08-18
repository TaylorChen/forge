package healthz

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/TaylorChen/forge/pkg/httpx"
)

func TestMountRouter(t *testing.T) {
	srv := httpx.NewServer(httpx.Options{Addr: ":0"})
	MountRouter(srv.Router())
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	srv.Srv.Handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("healthz code: %d", rr.Code)
	}
}
