package queryclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/optikklabs/optikk/internal/clierr"
)

func kindOf(t *testing.T, err error) clierr.Kind {
	t.Helper()
	var e *clierr.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v is not a *clierr.Error", err)
	}
	return e.Kind
}

func TestDoClassifiesAuthFailure(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"success":false,"error":{"code":"UNAUTHORIZED","message":"token expired"}}`))
	}))
	defer ts.Close()

	err := New(ts.URL, "tok", 0).do(context.Background(), "GET", "/v1/x", nil, nil)
	if kindOf(t, err) != clierr.Auth {
		t.Errorf("401 should classify as Auth, got %v", err)
	}
}

func TestDoClassifiesAPIFailure(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"success":false,"error":{"code":"QUERY_TIMEOUT","message":"too slow"}}`))
	}))
	defer ts.Close()

	err := New(ts.URL, "tok", 0).do(context.Background(), "GET", "/v1/x", nil, nil)
	var e *clierr.Error
	if !errors.As(err, &e) || e.Kind != clierr.API || e.APICode != "QUERY_TIMEOUT" {
		t.Errorf("500 should classify as API with the server code, got %v", err)
	}
}

func TestDoClassifiesNetworkFailure(t *testing.T) {
	// A closed server guarantees connection refused.
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	ts.Close()

	err := New(ts.URL, "tok", 0).do(context.Background(), "GET", "/v1/x", nil, nil)
	if kindOf(t, err) != clierr.Network {
		t.Errorf("dial failure should classify as Network, got %v", err)
	}
}

func TestErrorGroupPaths(t *testing.T) {
	var gotPath, gotMethod string
	var gotBody map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotMethod = r.URL.Path, r.Method
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decode body: %v", err)
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{"results":[{"groupId":"g1","sampleTraceId":"t1"}],"pageInfo":{"hasMore":false}}}`))
	}))
	defer ts.Close()

	resp, err := New(ts.URL, "tok", 0).ListErrorGroups(context.Background(), 1000, 2000, "checkout svc", 50, "")
	if err != nil {
		t.Fatalf("ListErrorGroups: %v", err)
	}
	if gotPath != "/api/v1/errors/groups/query" {
		t.Errorf("path = %q", gotPath)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q", gotMethod)
	}
	if gotBody["startMs"] != float64(1000) || gotBody["limit"] != float64(50) {
		t.Errorf("body = %#v", gotBody)
	}
	services, ok := gotBody["services"].([]any)
	if !ok || len(services) != 1 || services[0] != "checkout svc" {
		t.Errorf("services = %#v", gotBody["services"])
	}
	if len(resp.Results) != 1 || resp.Results[0].SampleTraceID != "t1" {
		t.Errorf("decode = %+v, want one group with sample_trace_id t1", resp)
	}
}

func TestVerifyDecodesTotals(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/ingestion/verify" {
			t.Errorf("path = %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{"logs":5,"spans":7,"metricDatapoints":11}}`))
	}))
	defer ts.Close()

	totals, err := New(ts.URL, "tok", 0).Verify(context.Background(), 0, 1)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if totals.Records != 23 || totals.Spans != 7 || totals.Logs != 5 || totals.MetricDatapoints != 11 {
		t.Errorf("totals = %+v", totals)
	}
}

func TestLogsByTracePath(t *testing.T) {
	var gotPath, gotQuery string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.RawQuery
		_, _ = w.Write([]byte(`{"success":true,"data":{"items":[{"id":"1","body":"hello"}]}}`))
	}))
	defer ts.Close()

	logs, err := New(ts.URL, "tok", 0).LogsByTrace(context.Background(), "abc123", 1000, 2000, 100)
	if err != nil {
		t.Fatalf("LogsByTrace: %v", err)
	}
	if gotPath != "/api/v1/logs/trace/abc123" || gotQuery != "startMs=1000&endMs=2000&limit=100" {
		t.Errorf("path=%q query=%q", gotPath, gotQuery)
	}
	if len(logs) != 1 || logs[0].Body != "hello" {
		t.Errorf("decode = %+v", logs)
	}
}

func TestGetJSONEncodesQueryValues(t *testing.T) {
	var rawQuery string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"success":true,"data":{"ok":true}}`))
	}))
	defer ts.Close()

	_, err := New(ts.URL, "tok", 0).GetJSON(context.Background(), "/v1/test", url.Values{
		"service": {"checkout & billing"},
		"tags":    {"one", "two"},
	})
	if err != nil {
		t.Fatalf("GetJSON: %v", err)
	}
	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		t.Fatalf("ParseQuery: %v", err)
	}
	if values.Get("service") != "checkout & billing" || strings.Join(values["tags"], ",") != "one,two" {
		t.Errorf("query values = %#v", values)
	}
}

func TestMuteMonitorUsesNativeDurationField(t *testing.T) {
	var body map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{}}`))
	}))
	defer ts.Close()

	if err := New(ts.URL, "tok", 0).MuteMonitor(context.Background(), 7, 3600); err != nil {
		t.Fatalf("MuteMonitor: %v", err)
	}
	if body["durationSec"] != float64(3600) {
		t.Errorf("body = %#v, want durationSec", body)
	}
	if _, exists := body["duration_sec"]; exists {
		t.Errorf("body contains obsolete duration_sec: %#v", body)
	}
}

func TestDashboardListDecodesNativeEnvelope(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":{"results":[{"id":4,"name":"API","iconColor":"blue","isFavorite":true,"createdAtMs":1767225600000}],"total":1}}`))
	}))
	defer ts.Close()

	pages, err := New(ts.URL, "tok", 0).ListDashboards(context.Background(), "", "", false, 50, "")
	if err != nil {
		t.Fatalf("ListDashboards: %v", err)
	}
	if len(pages.Results) != 1 || pages.Results[0].IconColor != "blue" || !pages.Results[0].IsFavorite {
		t.Errorf("pages = %#v", pages)
	}
}

func TestTraceSearchDecodesNativeTimingFields(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":{"results":[{"traceId":"t1","startMs":1000,"durationMs":12.5,"rootService":"api","rootOperation":"GET /","spanCount":2,"hasError":false}],"pageInfo":{"hasMore":false,"limit":20}}}`))
	}))
	defer ts.Close()

	resp, err := New(ts.URL, "tok", 0).SearchTraces(context.Background(), TracesQueryRequest{StartMs: 1, EndMs: 2, Limit: 20})
	if err != nil {
		t.Fatalf("SearchTraces: %v", err)
	}
	if len(resp.Results) != 1 || resp.Results[0].StartMs != 1000 || resp.Results[0].DurationMs != 12.5 {
		t.Errorf("response = %#v", resp)
	}
}

func TestCatalogCursors(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || q.Get("cursor") != "first" || strings.HasSuffix(r.URL.Path, "/monitors") && strings.Join(q["status"], ",") != "alert,warn" {
			t.Error(r.Method, r.URL)
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{"results":[{"id":1}],"pageInfo":{"limit":1,"hasMore":true,"nextCursor":"second"},"counts":{"alert":2},"total":2}}`))
	}))
	defer ts.Close()
	c := New(ts.URL, "tok", 1)
	pages, err := c.ListDashboards(t.Context(), "", "", false, 1, "first")
	if err != nil || pages.PageInfo.NextCursor != "second" || pages.Total == nil || *pages.Total != 2 {
		t.Fatal(pages, err)
	}
	monitors, err := c.ListMonitors(t.Context(), "triggered", "", "", "", nil, 1, "first")
	if err != nil || monitors.PageInfo.NextCursor != "second" || monitors.Counts["alert"] != 2 {
		t.Fatal(monitors, err)
	}
}

func TestExportImport(t *testing.T) {
	spec, err := os.ReadFile("testdata/widget.json")
	if err != nil {
		t.Fatal(err)
	}
	var calls []string
	var posted CreatePageRequest
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		if r.Method == "POST" {
			if err := json.NewDecoder(r.Body).Decode(&posted); err != nil {
				t.Error(err)
			}
		}
		fmt.Fprintf(w, `{"success":true,"data":{"id":7,"name":"old","widgets":[{"id":2,"spec":%s,"position":4}]}}`, spec)
	}))
	defer ts.Close()
	c := New(ts.URL, "token", 1)
	export, err := c.ExportDashboard(t.Context(), 7)
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.CreateDashboard(t.Context(), export.ImportRequest("copy"))
	if err != nil || strings.Join(calls, ",") != "GET /api/v1/dashboard-pages/7,POST /api/v1/dashboard-pages" || posted.Name != "copy" || len(posted.Widgets) != 1 || posted.Widgets[0].Position != 4 {
		t.Fatal(err, calls, posted)
	}
}
