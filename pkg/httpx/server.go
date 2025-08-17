package httpx

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/TaylorChen/forge/pkg/config"
)

type Server struct {
	d   *nativeDispatcher
	Srv *http.Server
}

type Options struct {
	Addr            string
	ReadTimeoutSec  int
	WriteTimeoutSec int
	Engine          string // reserved; currently native-only
}

func NewServer(opts Options) *Server {
	d := &nativeDispatcher{}
	srv := &http.Server{
		Addr:         opts.Addr,
		Handler:      d,
		ReadTimeout:  time.Duration(opts.ReadTimeoutSec) * time.Second,
		WriteTimeout: time.Duration(opts.WriteTimeoutSec) * time.Second,
	}
	return &Server{d: d, Srv: srv}
}

// FromConfig constructs Server from AppConfig.
func FromConfig(cfg *config.AppConfig) *Server {
	return NewServer(Options{Addr: cfg.HTTP.Addr, ReadTimeoutSec: cfg.HTTP.ReadTimeoutSec, WriteTimeoutSec: cfg.HTTP.WriteTimeoutSec, Engine: cfg.HTTP.Engine})
}

// Router returns an abstract Router for registering routes.
func (s *Server) Router() Router { return newNativeRouter(s.d) }

func (s *Server) Start() error {
	log.Printf("httpx: native http server on %s", s.Srv.Addr)
	return s.Srv.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error { return s.Srv.Shutdown(ctx) }
