package grpcx

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// RequestIDUnary injects/propagates X-Request-ID via metadata.
func RequestIDUnary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return handler(ctx, req)
		}
		vals := md.Get("x-request-id")
		if len(vals) == 0 {
			// allow downstream handler to set if needed
			return handler(ctx, req)
		}
		return handler(ctx, ctx)
	}
}

// TimeoutUnary applies a per-RPC timeout if none is set.
func TimeoutUnary(defaultTimeout time.Duration) grpc.UnaryServerInterceptor {
	if defaultTimeout <= 0 {
		defaultTimeout = 5 * time.Second
	}
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		dl, ok := ctx.Deadline()
		if ok && time.Until(dl) > 0 {
			return handler(ctx, req)
		}
		c, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()
		return handler(c, req)
	}
}

// ChainUnary composes interceptors in order.
func ChainUnary(inters ...grpc.UnaryServerInterceptor) grpc.UnaryServerInterceptor {
	n := len(inters)
	if n == 0 {
		return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
			return handler(ctx, req)
		}
	}
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		h := handler
		for i := n - 1; i >= 0; i-- {
			inter := inters[i]
			next := h
			h = func(c context.Context, r interface{}) (interface{}, error) { return inter(c, r, info, next) }
		}
		return h(ctx, req)
	}
}
