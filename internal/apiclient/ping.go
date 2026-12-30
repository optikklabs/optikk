package apiclient

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	commonv1 "github.com/optikklabs/proto/gen/go/optikk/query/common/v1"
	metav1 "github.com/optikklabs/proto/gen/go/optikk/query/meta/v1"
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

type CLIVersionInfo struct {
	LatestVersion       string
	MinSupportedVersion string
	ReleaseURL          string
}

func LatestCLIVersion(ctx context.Context, target string) (CLIVersionInfo, error) {
	conn, err := grpcx.Dial(target, "", 0, false)
	if err != nil {
		return CLIVersionInfo{}, clierr.Unreachable(target, err)
	}
	defer func() { _ = conn.Close() }()
	return LatestCLIVersionConn(ctx, target, conn)
}

func LatestCLIVersionConn(ctx context.Context, target string, conn *grpc.ClientConn) (CLIVersionInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	resp, err := metav1.NewMetaServiceClient(conn).GetLatestCLIVersion(ctx, &commonv1.Empty{})
	if err != nil {
		return CLIVersionInfo{}, clierr.FromGRPC(target, "MetaService.GetLatestCLIVersion", err)
	}
	return CLIVersionInfo{
		LatestVersion:       resp.LatestVersion,
		MinSupportedVersion: resp.MinSupportedVersion,
		ReleaseURL:          resp.ReleaseUrl,
	}, nil
}
