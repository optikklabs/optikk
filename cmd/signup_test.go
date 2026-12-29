package cmd

import "testing"

func TestOTLPEndpoint(t *testing.T) {
	cases := []struct {
		name   string
		target string
		want   string
	}{
		{name: "localhost", target: "localhost:19092", want: "http://localhost:4318"},
		{name: "hosted grpc host swaps to ingest", target: "grpc.optikk.in:443", want: "https://ingest.optikk.in:4318"},
		{name: "grpcs scheme swaps grpc to ingest", target: "grpcs://grpc.optikk.in:443", want: "https://ingest.optikk.in:4318"},
		{name: "bare ip keeps host", target: "10.0.0.5:443", want: "https://10.0.0.5:4318"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := otlpEndpoint(tc.target); got != tc.want {
				t.Errorf("otlpEndpoint(%q) = %q, want %q", tc.target, got, tc.want)
			}
		})
	}
}

func TestOTLPEndpointEnvOverride(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "https://custom:9999")
	if got := otlpEndpoint("grpc.optikk.in:443"); got != "https://custom:9999" {
		t.Errorf("otlpEndpoint with env override = %q, want the env value", got)
	}
}
