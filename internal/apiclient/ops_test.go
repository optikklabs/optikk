package apiclient

import (
	"context"
	"errors"
	"net"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	authv1 "github.com/optikklabs/proto/gen/go/optikk/query/auth/v1"
	commonv1 "github.com/optikklabs/proto/gen/go/optikk/query/common/v1"
)

type fakeAuthServer struct {
	authv1.UnimplementedAuthServiceServer
	startDeviceFn   func(context.Context, *authv1.StartDeviceAuthRequest) (*authv1.DeviceCodeResponse, error)
	watchDeviceFn   func(*authv1.WatchDeviceAuthRequest, grpc.ServerStreamingServer[authv1.WatchDeviceAuthResponse]) error
	approveDeviceFn func(context.Context, *authv1.ApproveDeviceRequest) (*commonv1.OKResponse, error)
	refreshCLIFn    func(context.Context, *authv1.RefreshCLITokenRequest) (*authv1.CLISession, error)
}

func (f *fakeAuthServer) StartDeviceAuth(ctx context.Context, req *authv1.StartDeviceAuthRequest) (*authv1.DeviceCodeResponse, error) {
	return f.startDeviceFn(ctx, req)
}

func (f *fakeAuthServer) WatchDeviceAuth(req *authv1.WatchDeviceAuthRequest, stream grpc.ServerStreamingServer[authv1.WatchDeviceAuthResponse]) error {
	return f.watchDeviceFn(req, stream)
}

func (f *fakeAuthServer) ApproveDevice(ctx context.Context, req *authv1.ApproveDeviceRequest) (*commonv1.OKResponse, error) {
	return f.approveDeviceFn(ctx, req)
}

func (f *fakeAuthServer) RefreshCLIToken(ctx context.Context, req *authv1.RefreshCLITokenRequest) (*authv1.CLISession, error) {
	return f.refreshCLIFn(ctx, req)
}

func startFakeAuthConn(t *testing.T, svc authv1.AuthServiceServer) *grpc.ClientConn {
	t.Helper()
	lis := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	authv1.RegisterAuthServiceServer(srv, svc)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("grpc.NewClient: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestStartDeviceAuth(t *testing.T) {
	t.Parallel()
	conn := startFakeAuthConn(t, &fakeAuthServer{
		startDeviceFn: func(_ context.Context, req *authv1.StartDeviceAuthRequest) (*authv1.DeviceCodeResponse, error) {
			if req.DeviceName != "dev-laptop" {
				t.Errorf("deviceName = %q, want dev-laptop", req.DeviceName)
			}
			return &authv1.DeviceCodeResponse{
				DeviceCode:              "device-secret",
				UserCode:                "ABCD-2345",
				VerificationUri:         "https://app.optikk.in/device",
				VerificationUriComplete: "https://app.optikk.in/device?userCode=ABCD-2345",
				Interval:                3,
				ExpiresIn:               600,
			}, nil
		},
	})
	result, err := NewWithConn("grpc.optikk.in:443", conn).StartDeviceAuth(context.Background(), "dev-laptop")
	if err != nil {
		t.Fatalf("StartDeviceAuth: %v", err)
	}
	if result.DeviceCode != "device-secret" || result.UserCode != "ABCD-2345" || result.ExpiresIn != 600 {
		t.Fatalf("result = %#v", result)
	}
}

func TestApproveDevice(t *testing.T) {
	t.Parallel()
	var gotUserCode string
	conn := startFakeAuthConn(t, &fakeAuthServer{
		approveDeviceFn: func(_ context.Context, req *authv1.ApproveDeviceRequest) (*commonv1.OKResponse, error) {
			gotUserCode = req.UserCode
			return &commonv1.OKResponse{Ok: true}, nil
		},
	})
	client := NewWithConn("grpc.optikk.in:443", conn)
	if err := client.ApproveDevice(context.Background(), "ABCD-2345"); err != nil {
		t.Fatalf("ApproveDevice: %v", err)
	}
	if gotUserCode != "ABCD-2345" {
		t.Errorf("got userCode=%q", gotUserCode)
	}
}

func TestWatchDeviceAuth(t *testing.T) {
	t.Parallel()
	t.Run("complete", func(t *testing.T) {
		conn := startFakeAuthConn(t, &fakeAuthServer{
			watchDeviceFn: func(_ *authv1.WatchDeviceAuthRequest, stream grpc.ServerStreamingServer[authv1.WatchDeviceAuthResponse]) error {
				if err := stream.Send(&authv1.WatchDeviceAuthResponse{Status: authv1.DeviceAuthStatus_DEVICE_AUTH_STATUS_PENDING, Heartbeat: true}); err != nil {
					return err
				}
				return stream.Send(&authv1.WatchDeviceAuthResponse{
					Status: authv1.DeviceAuthStatus_DEVICE_AUTH_STATUS_COMPLETE,
					Session: &authv1.CLISession{
						AccessToken:  "at",
						RefreshToken: "rt",
						User:         &authv1.AuthUserSummary{Id: 1, Email: "a@b.c"},
						Tenant:       &authv1.AuthTenantSummary{Id: 9, Name: "acme"},
					},
				})
			},
		})
		sess, err := NewWithConn("grpc.optikk.in:443", conn).WatchDeviceAuth(context.Background(), "dev-code")
		if err != nil {
			t.Fatalf("WatchDeviceAuth: %v", err)
		}
		if sess.AccessToken != "at" || sess.RefreshToken != "rt" || sess.Tenant.ID != 9 {
			t.Fatalf("unexpected session: %#v", sess)
		}
	})

	t.Run("access denied", func(t *testing.T) {
		conn := startFakeAuthConn(t, &fakeAuthServer{
			watchDeviceFn: func(_ *authv1.WatchDeviceAuthRequest, stream grpc.ServerStreamingServer[authv1.WatchDeviceAuthResponse]) error {
				return stream.Send(&authv1.WatchDeviceAuthResponse{Status: authv1.DeviceAuthStatus_DEVICE_AUTH_STATUS_ACCESS_DENIED})
			},
		})
		_, err := NewWithConn("grpc.optikk.in:443", conn).WatchDeviceAuth(context.Background(), "dev-code")
		if !errors.Is(err, ErrAccessDenied) {
			t.Fatalf("want ErrAccessDenied, got %v", err)
		}
	})
}
