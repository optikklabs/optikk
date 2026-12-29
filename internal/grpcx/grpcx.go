package grpcx

import (
	"context"
	"crypto/tls"
	"strconv"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/encoding/gzip"
	"google.golang.org/grpc/keepalive"

	commonv1 "github.com/optikklabs/proto/gen/go/optikk/query/common/v1"
)

const DefaultTimeout = 30 * time.Second

type callCredentials struct {
	token    string
	tenantID int64
}

func (c callCredentials) GetRequestMetadata(context.Context, ...string) (map[string]string, error) {
	md := make(map[string]string, 2)
	if c.token != "" {
		md["authorization"] = "Bearer " + c.token
	}
	if c.tenantID > 0 {
		md["x-tenant-id"] = strconv.FormatInt(c.tenantID, 10)
	}
	return md, nil
}

func (callCredentials) RequireTransportSecurity() bool { return true }

// Dial opens a TLS 1.3 gRPC channel using system root CAs with gzip enabled.
func Dial(target, token string, tenantID int64, streaming bool) (*grpc.ClientConn, error) {
	creds := credentials.NewTLS(&tls.Config{
		MinVersion: tls.VersionTLS13,
	})
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(creds),
		grpc.WithDefaultCallOptions(grpc.UseCompressor(gzip.Name)),
	}
	if token != "" || tenantID > 0 {
		opts = append(opts, grpc.WithPerRPCCredentials(callCredentials{
			token:    token,
			tenantID: tenantID,
		}))
	}
	if streaming {
		opts = append(opts, grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                20 * time.Second,
			Timeout:             10 * time.Second,
			PermitWithoutStream: false,
		}))
	}
	return grpc.NewClient(target, opts...)
}

func FilterOpFromString(op string) commonv1.FilterOp {
	switch strings.ToLower(strings.TrimSpace(op)) {
	case "eq":
		return commonv1.FilterOp_FILTER_OP_EQ
	case "neq":
		return commonv1.FilterOp_FILTER_OP_NEQ
	case "contains":
		return commonv1.FilterOp_FILTER_OP_CONTAINS
	case "regex":
		return commonv1.FilterOp_FILTER_OP_REGEX
	case "gt":
		return commonv1.FilterOp_FILTER_OP_GT
	case "gte":
		return commonv1.FilterOp_FILTER_OP_GTE
	case "lt":
		return commonv1.FilterOp_FILTER_OP_LT
	case "lte":
		return commonv1.FilterOp_FILTER_OP_LTE
	case "exists":
		return commonv1.FilterOp_FILTER_OP_EXISTS
	case "not_exists":
		return commonv1.FilterOp_FILTER_OP_NOT_EXISTS
	default:
		return commonv1.FilterOp_FILTER_OP_UNSPECIFIED
	}
}
