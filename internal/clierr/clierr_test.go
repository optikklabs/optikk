package clierr

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestExitCodes(t *testing.T) {
	cases := []struct {
		kind Kind
		want int
	}{
		{Internal, 1}, {Usage, 2}, {Auth, 3}, {Network, 4}, {API, 5},
	}
	for _, tc := range cases {
		if got := ExitCode(New(tc.kind, "boom", "")); got != tc.want {
			t.Errorf("ExitCode(kind %d) = %d, want %d", tc.kind, got, tc.want)
		}
	}
	if got := ExitCode(errors.New("plain")); got != 1 {
		t.Errorf("ExitCode(plain error) = %d, want 1", got)
	}
}

func TestExitCodeSeesWrappedErrors(t *testing.T) {
	wrapped := fmt.Errorf("context: %w", New(Auth, "no token", "log in"))
	if got := ExitCode(wrapped); got != 3 {
		t.Errorf("ExitCode(wrapped auth) = %d, want 3", got)
	}
	if got := Hint(wrapped); got != "log in" {
		t.Errorf("Hint(wrapped) = %q, want %q", got, "log in")
	}
}

func TestRenderJSON(t *testing.T) {
	st, _ := status.New(codes.NotFound, "missing").WithDetails(&errdetails.ErrorInfo{Reason: "NOT_FOUND"})
	var b strings.Builder
	RenderJSON(&b, FromGRPC("grpc.optikk.in:443", "ErrorsService.GetErrorGroup", st.Err()))

	var env map[string]any
	if uerr := json.Unmarshal([]byte(b.String()), &env); uerr != nil {
		t.Fatalf("envelope is not valid JSON: %v\n%s", uerr, b.String())
	}
	if env["code"] != "api" || env["api_code"] != "NOT_FOUND" || env["exit_code"] != float64(5) {
		t.Errorf("envelope = %v, want code=api api_code=NOT_FOUND exit_code=5", env)
	}
	if !strings.HasSuffix(b.String(), "\n") || strings.Count(b.String(), "\n") != 1 {
		t.Errorf("envelope must be exactly one line, got %q", b.String())
	}
}

func TestFromGRPCClassification(t *testing.T) {
	for _, code := range []codes.Code{codes.Unauthenticated, codes.PermissionDenied} {
		if e := FromGRPC("grpc.optikk.in:443", "Svc.Op", status.Error(code, "nope")); e.Kind != Auth {
			t.Errorf("code %v: got kind %d, want Auth", code, e.Kind)
		}
	}
	for _, code := range []codes.Code{codes.Unavailable, codes.DeadlineExceeded} {
		if e := FromGRPC("grpc.optikk.in:443", "Svc.Op", status.Error(code, "down")); e.Kind != Network {
			t.Errorf("code %v: got kind %d, want Network", code, e.Kind)
		}
	}
	st, _ := status.New(codes.Internal, "boom").WithDetails(&errdetails.ErrorInfo{Reason: "INTERNAL"})
	e := FromGRPC("grpc.optikk.in:443", "Svc.Op", st.Err())
	if e.Kind != API || e.APICode != "INTERNAL" {
		t.Errorf("got kind %d apiCode %q, want API/INTERNAL", e.Kind, e.APICode)
	}
	if e := FromGRPC("grpc.optikk.in:443", "Svc.Op", status.Error(codes.NotFound, "")); !strings.Contains(e.Msg, "NotFound") {
		t.Errorf("empty msg = %q, want gRPC code fallback", e.Msg)
	}
}

func TestUnreachable(t *testing.T) {
	e := Unreachable("grpc.optikk.in:443", errors.New("dial tcp: refused"))
	if e.Kind != Network || e.Hint == "" {
		t.Errorf("Unreachable = kind %d hint %q, want Network with a hint", e.Kind, e.Hint)
	}
}
