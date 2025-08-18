package swagger

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/TaylorChen/forge/pkg/httpx"
)

func TestMountFileInlineAndFile(t *testing.T) {
	// inline json
	srv := httpx.NewServer(httpx.Options{Addr: ":0"})
	MountFile(srv.Router(), `{"openapi":"3.0.0","info":{"title":"t","version":"0"}}`)
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil)
	srv.Srv.Handler.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("inline code: %d", rr.Code)
	}

	// file path
	_ = os.WriteFile("_doc.json", []byte(`{"openapi":"3.0.0"}`), 0o644)
	defer os.Remove("_doc.json")
	srv2 := httpx.NewServer(httpx.Options{Addr: ":0"})
	MountFile(srv2.Router(), "_doc.json")
	rr2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil)
	srv2.Srv.Handler.ServeHTTP(rr2, req2)
	if rr2.Code != 200 {
		t.Fatalf("file code: %d", rr2.Code)
	}
}
