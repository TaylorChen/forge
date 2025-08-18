package grpcx

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc"
)

func TestChainUnary(t *testing.T) {
	order := []int{}
	i1 := func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		order = append(order, 1)
		return handler(ctx, req)
	}
	i2 := func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		order = append(order, 2)
		return handler(ctx, req)
	}
	h := func(ctx context.Context, req interface{}) (interface{}, error) {
		order = append(order, 3)
		return "ok", nil
	}
	_, _ = ChainUnary(i1, i2)(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/t"}, h)
	if len(order) != 3 || order[0] != 1 || order[1] != 2 || order[2] != 3 {
		t.Fatalf("unexpected order: %v", order)
	}
}

func TestTimeoutUnary(t *testing.T) {
	h := func(ctx context.Context, req interface{}) (interface{}, error) {
		_, _ = ctx.Deadline()
		return "ok", nil
	}
	_, err := TimeoutUnary(10*time.Millisecond)(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/t"}, h)
	if err != nil {
		t.Fatalf("timeout unary err: %v", err)
	}
}
