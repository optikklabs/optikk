package apiclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStartDeviceAuthUsesCamelCaseResponse(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/auth/device/code" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{"deviceCode":"device-secret","userCode":"ABCD-2345","verificationUri":"https://app.optikk.in/device","verificationUriComplete":"https://app.optikk.in/device?userCode=ABCD-2345","interval":3,"expiresIn":600}}`))
	}))
	t.Cleanup(server.Close)

	result, err := New(server.URL).StartDeviceAuth(context.Background(), "dev-laptop")
	if err != nil {
		t.Fatalf("StartDeviceAuth: %v", err)
	}
	if result.DeviceCode != "device-secret" || result.UserCode != "ABCD-2345" || result.VerificationURIComplete != "https://app.optikk.in/device?userCode=ABCD-2345" || result.ExpiresIn != 600 {
		t.Fatalf("result = %#v", result)
	}
}

func TestStartDeviceAuthRejectsLegacySnakeCaseResponse(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":{"device_code":"device-secret","user_code":"ABCD-2345","interval":3,"expires_in":600}}`))
	}))
	t.Cleanup(server.Close)

	if _, err := New(server.URL).StartDeviceAuth(context.Background(), "dev-laptop"); err == nil {
		t.Fatal("StartDeviceAuth accepted a legacy snake_case response")
	}
}

func TestDeviceRequestsUseCamelCase(t *testing.T) {
	t.Parallel()

	requests := make(chan map[string]string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		requests <- body
		if r.URL.Path == "/api/v1/auth/device/token" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"success":false,"error":{"code":"VALIDATION","message":"authorization_pending"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{}}`))
	}))
	t.Cleanup(server.Close)

	client := New(server.URL)
	pollRes, err := client.PollDeviceToken(context.Background(), "device-secret")
	if err != nil {
		t.Fatalf("PollDeviceToken: %v", err)
	}
	if pollRes.Status != "authorization_pending" {
		t.Fatalf("pollRes.Status = %q, want authorization_pending", pollRes.Status)
	}
	if err := client.ApproveDevice(context.Background(), "ABCD-2345"); err != nil {
		t.Fatalf("ApproveDevice: %v", err)
	}

	pollBody := <-requests
	approveBody := <-requests
	if pollBody["deviceCode"] != "device-secret" || len(pollBody) != 1 {
		t.Errorf("poll body = %#v", pollBody)
	}
	if approveBody["userCode"] != "ABCD-2345" || len(approveBody) != 1 {
		t.Errorf("approve body = %#v", approveBody)
	}
}
