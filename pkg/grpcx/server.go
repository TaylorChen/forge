package grpcx

import (
	"context"
	"net"

	"github.com/TaylorChen/forge/pkg/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

type Server struct {
	srv *grpc.Server
	lis net.Listener
}

func New(cfg *config.AppConfig, opts ...grpc.ServerOption) (*Server, error) {
	lis, err := net.Listen("tcp", cfg.GRPC.Addr)
	if err != nil {
		return nil, err
	}
	s := grpc.NewServer(opts...)
	// register standard services
	healthpb.RegisterHealthServer(s, health.NewServer())
	reflection.Register(s)
	return &Server{srv: s, lis: lis}, nil
}

func (s *Server) Serve() error  { return s.srv.Serve(s.lis) }
func (s *Server) GracefulStop() { s.srv.GracefulStop() }
func (s *Server) Stop()         { s.srv.Stop() }

// Shutdown tries graceful stop with context, falls back to Stop on deadline.
func (s *Server) Shutdown(ctx context.Context) {
	done := make(chan struct{})
	go func() { s.GracefulStop(); close(done) }()
	select {
	case <-ctx.Done():
		s.Stop()
	case <-done:
	}
}
