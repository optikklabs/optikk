package endpoint

import (
	"errors"
	"testing"
)

func TestResolve(t *testing.T) {
	tests := []struct {
		name        string
		explicit    string
		contextAddr string
		want        string
	}{
		{name: "defaults to hosted grpc", want: GRPCAddr},
		{name: "context wins over default", contextAddr: "grpc.example.com:443", want: "grpc.example.com:443"},
		{name: "explicit wins over context", explicit: "flag.example.com:8443", contextAddr: "ctx.example.com:443", want: "flag.example.com:8443"},
		{name: "blank explicit falls back to context", explicit: "  ", contextAddr: "grpc.example.com", want: "grpc.example.com:443"},
		{name: "grpcs scheme normalized", explicit: "grpcs://grpc.example.com/", want: "grpc.example.com:443"},
		{name: "grpcs scheme with port", explicit: "grpcs://grpc.example.com:9443", want: "grpc.example.com:9443"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Resolve(tt.explicit, tt.contextAddr)
			if err != nil {
				t.Fatalf("Resolve(%q, %q): %v", tt.explicit, tt.contextAddr, err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolveRejectsLegacyAndInsecure(t *testing.T) {
	bad := []string{
		"http://localhost:19090",
		"https://api.optikk.in",
		"grpc://grpc.optikk.in:443",
		"ftp://grpc.optikk.in",
		"grpcs://",
		"grpc.optikk.in/api",
	}
	for _, raw := range bad {
		t.Run(raw, func(t *testing.T) {
			if _, err := Resolve(raw, ""); !errors.Is(err, ErrInsecure) {
				t.Errorf("Resolve(%q) = %v, want ErrInsecure", raw, err)
			}
		})
	}
}
