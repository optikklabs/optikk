package apiclient

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/optikklabs/optikk/v2/internal/grpcx"
)

func Ping(ctx context.Context, target string) error {
	conn, err := grpcx.Dial(target, "", 0, false)
	if err != nil {
		return clierr.Unreachable(target, err)
	}
	defer func() { _ = conn.Close() }()
	return PingConn(ctx, target, conn)
}

func PingConn(ctx context.Context, target string, conn *grpc.ClientConn) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	resp, err := healthpb.NewHealthClient(conn).Check(ctx, &healthpb.HealthCheckRequest{})
	if err != nil {
		return clierr.FromGRPC(target, "Health.Check", err)
	}
	if resp.Status != healthpb.HealthCheckResponse_SERVING {
		return fmt.Errorf("%s health status: %s", target, resp.Status)
	}
	return nil
}
