package cmd

import (
	"testing"

	"github.com/optikklabs/optikk/v2/internal/apiclient"
)

func TestResolveOTLPEndpointEnvOverride(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "https://custom:9999")
	got, err := resolveOTLPInfo(t.Context(), nil, "ok_test")
	if err != nil {
		t.Fatalf("resolveOTLPEndpoint: %v", err)
	}
	if got.Endpoint != "https://custom:9999" || got.Headers != "x-api-key=ok_test" {
		t.Errorf("got %+v, want env override", got)
	}
}

func TestNewSignupDocPendingOmitsOTLP(t *testing.T) {
	doc := newSignupDoc(apiclient.SignupResult{Message: "check your email"}, nil)
	if doc.Status != signupStatusPending || doc.OTLP != nil {
		t.Errorf("unexpected pending doc: %+v", doc)
	}
}
