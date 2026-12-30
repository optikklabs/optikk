package queryclient

import (
	"context"
	"errors"
	"net"
	"os"
	"encoding/json"
	"strings"
	"testing"

	"google.golang.org/protobuf/types/known/structpb"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	commonv1 "github.com/optikklabs/proto/gen/go/optikk/query/common/v1"
	dashboardsv1 "github.com/optikklabs/proto/gen/go/optikk/query/dashboards/v1"
	errorsv1 "github.com/optikklabs/proto/gen/go/optikk/query/errors/v1"
	ingestionv1 "github.com/optikklabs/proto/gen/go/optikk/query/ingestion/v1"
	logsv1 "github.com/optikklabs/proto/gen/go/optikk/query/logs/v1"
	monitorsv1 "github.com/optikklabs/proto/gen/go/optikk/query/monitors/v1"
	tracesv1 "github.com/optikklabs/proto/gen/go/optikk/query/traces/v1"
	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/optikklabs/optikk/v2/internal/dsl"
)

type fakeErrorsServer struct {
	errorsv1.UnimplementedErrorsServiceServer
	queryFn func(context.Context, *errorsv1.QueryErrorGroupsRequest) (*errorsv1.QueryErrorGroupsResponse, error)
}

func (f *fakeErrorsServer) QueryErrorGroups(ctx context.Context, req *errorsv1.QueryErrorGroupsRequest) (*errorsv1.QueryErrorGroupsResponse, error) {
	return f.queryFn(ctx, req)
}

type fakeIngestionServer struct {
	ingestionv1.UnimplementedIngestionServiceServer
}

func (fakeIngestionServer) VerifyIngestion(context.Context, *commonv1.TimeRange) (*ingestionv1.SignalCounts, error) {
	return &ingestionv1.SignalCounts{Logs: 5, Spans: 7, MetricDatapoints: 11}, nil
}

type fakeLogsServer struct {
	logsv1.UnimplementedLogsServiceServer
	byTraceFn func(context.Context, *logsv1.GetLogsByTraceRequest) (*logsv1.LogsListResponse, error)
	tailFn    func(*logsv1.TailLogsRequest, grpc.ServerStreamingServer[logsv1.TailLogsEvent]) error
}

func (f *fakeLogsServer) GetLogsByTrace(ctx context.Context, req *logsv1.GetLogsByTraceRequest) (*logsv1.LogsListResponse, error) {
	return f.byTraceFn(ctx, req)
}

func (f *fakeLogsServer) TailLogs(req *logsv1.TailLogsRequest, stream grpc.ServerStreamingServer[logsv1.TailLogsEvent]) error {
	return f.tailFn(req, stream)
}

type fakeTracesServer struct {
	tracesv1.UnimplementedTracesServiceServer
	queryFn func(context.Context, *tracesv1.QueryTracesRequest) (*tracesv1.QueryTracesResponse, error)
	tailFn  func(*tracesv1.TailTracesRequest, grpc.ServerStreamingServer[tracesv1.TailTracesEvent]) error
}

func (f *fakeTracesServer) QueryTraces(ctx context.Context, req *tracesv1.QueryTracesRequest) (*tracesv1.QueryTracesResponse, error) {
	return f.queryFn(ctx, req)
}

func (f *fakeTracesServer) TailTraces(req *tracesv1.TailTracesRequest, stream grpc.ServerStreamingServer[tracesv1.TailTracesEvent]) error {
	return f.tailFn(req, stream)
}

type fakeDashboardsServer struct {
	dashboardsv1.UnimplementedDashboardsServiceServer
	listFn   func(context.Context, *dashboardsv1.ListPagesRequest) (*dashboardsv1.ListPagesResponse, error)
	getFn    func(context.Context, *dashboardsv1.GetPageRequest) (*dashboardsv1.DashboardPageDetail, error)
	createFn func(context.Context, *dashboardsv1.CreatePageRequest) (*dashboardsv1.DashboardPage, error)
	updateFn func(context.Context, *dashboardsv1.UpdatePageRequest) (*dashboardsv1.DashboardPage, error)
}

func (f *fakeDashboardsServer) ListPages(ctx context.Context, req *dashboardsv1.ListPagesRequest) (*dashboardsv1.ListPagesResponse, error) {
	return f.listFn(ctx, req)
}
func (f *fakeDashboardsServer) GetPage(ctx context.Context, req *dashboardsv1.GetPageRequest) (*dashboardsv1.DashboardPageDetail, error) {
	return f.getFn(ctx, req)
}
func (f *fakeDashboardsServer) CreatePage(ctx context.Context, req *dashboardsv1.CreatePageRequest) (*dashboardsv1.DashboardPage, error) {
	return f.createFn(ctx, req)
}
func (f *fakeDashboardsServer) UpdatePage(ctx context.Context, req *dashboardsv1.UpdatePageRequest) (*dashboardsv1.DashboardPage, error) {
	return f.updateFn(ctx, req)
}

type fakeMonitorsServer struct {
	monitorsv1.UnimplementedMonitorsServiceServer
	listFn  func(context.Context, *monitorsv1.ListMonitorsRequest) (*monitorsv1.ListMonitorsResponse, error)
	muteFn  func(context.Context, *monitorsv1.MuteMonitorRequest) (*commonv1.OKResponse, error)
	watchFn func(*monitorsv1.WatchMonitorEventsRequest, grpc.ServerStreamingServer[monitorsv1.WatchMonitorEventsResponse]) error
}

func (f *fakeMonitorsServer) ListMonitors(ctx context.Context, req *monitorsv1.ListMonitorsRequest) (*monitorsv1.ListMonitorsResponse, error) {
	return f.listFn(ctx, req)
}
func (f *fakeMonitorsServer) MuteMonitor(ctx context.Context, req *monitorsv1.MuteMonitorRequest) (*commonv1.OKResponse, error) {
	return f.muteFn(ctx, req)
}
func (f *fakeMonitorsServer) WatchMonitorEvents(req *monitorsv1.WatchMonitorEventsRequest, stream grpc.ServerStreamingServer[monitorsv1.WatchMonitorEventsResponse]) error {
	return f.watchFn(req, stream)
}

func newTestClient(t *testing.T, register func(*grpc.Server)) *Client {
	t.Helper()
	lis := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	register(srv)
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
	return NewWithConn("grpc.optikk.in:443", conn, "tok", 1)
}

func kindOf(t *testing.T, err error) clierr.Kind {
	t.Helper()
	var e *clierr.Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v is not a *clierr.Error", err)
	}
	return e.Kind
}

func TestErrorClassification(t *testing.T) {
	c := newTestClient(t, func(s *grpc.Server) {
		errorsv1.RegisterErrorsServiceServer(s, &fakeErrorsServer{
			queryFn: func(context.Context, *errorsv1.QueryErrorGroupsRequest) (*errorsv1.QueryErrorGroupsResponse, error) {
				return nil, status.Error(codes.Unauthenticated, "token expired")
			},
		})
	})
	_, err := c.ListErrorGroups(context.Background(), 1, 2, "", 10, "")
	if kindOf(t, err) != clierr.Auth {
		t.Fatalf("want Auth, got %v", err)
	}

	c2 := newTestClient(t, func(s *grpc.Server) {
		errorsv1.RegisterErrorsServiceServer(s, &fakeErrorsServer{
			queryFn: func(context.Context, *errorsv1.QueryErrorGroupsRequest) (*errorsv1.QueryErrorGroupsResponse, error) {
				st, _ := status.New(codes.Internal, "too slow").WithDetails(&errdetails.ErrorInfo{Reason: "QUERY_TIMEOUT"})
				return nil, st.Err()
			},
		})
	})
	_, err = c2.ListErrorGroups(context.Background(), 1, 2, "", 10, "")
	var e *clierr.Error
	if !errors.As(err, &e) || e.Kind != clierr.API || e.APICode != "QUERY_TIMEOUT" {
		t.Fatalf("want API/QUERY_TIMEOUT, got %v", err)
	}
}

func TestErrorGroupsAndVerify(t *testing.T) {
	var gotReq *errorsv1.QueryErrorGroupsRequest
	c := newTestClient(t, func(s *grpc.Server) {
		errorsv1.RegisterErrorsServiceServer(s, &fakeErrorsServer{
			queryFn: func(_ context.Context, req *errorsv1.QueryErrorGroupsRequest) (*errorsv1.QueryErrorGroupsResponse, error) {
				gotReq = req
				return &errorsv1.QueryErrorGroupsResponse{
					Results:  []*errorsv1.ErrorGroup{{GroupId: "g1", SampleTraceId: "t1"}},
					PageInfo: &commonv1.PageInfo{HasMore: false},
				}, nil
			},
		})
		ingestionv1.RegisterIngestionServiceServer(s, fakeIngestionServer{})
	})

	resp, err := c.ListErrorGroups(context.Background(), 1000, 2000, "checkout svc", 50, "")
	if err != nil {
		t.Fatalf("ListErrorGroups: %v", err)
	}
	if gotReq.Filters.StartMs != 1000 || gotReq.Limit != 50 || strings.Join(gotReq.Filters.Services, ",") != "checkout svc" {
		t.Errorf("req = %+v", gotReq)
	}
	if len(resp.Results) != 1 || resp.Results[0].SampleTraceID != "t1" {
		t.Errorf("resp = %+v", resp)
	}

	totals, err := c.Verify(context.Background(), 0, 1)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if totals.Records != 23 || totals.Spans != 7 || totals.Logs != 5 || totals.MetricDatapoints != 11 {
		t.Errorf("totals = %+v", totals)
	}
}

func TestLogsAndTracesAndStreaming(t *testing.T) {
	c := newTestClient(t, func(s *grpc.Server) {
		logsv1.RegisterLogsServiceServer(s, &fakeLogsServer{
			byTraceFn: func(_ context.Context, req *logsv1.GetLogsByTraceRequest) (*logsv1.LogsListResponse, error) {
				if req.TraceId != "abc123" || req.StartMs != 1000 || req.EndMs != 2000 || req.Limit != 100 {
					t.Errorf("unexpected req: %+v", req)
				}
				return &logsv1.LogsListResponse{Items: []*logsv1.Log{{Id: "1", Body: "hello"}}}, nil
			},
			tailFn: func(_ *logsv1.TailLogsRequest, stream grpc.ServerStreamingServer[logsv1.TailLogsEvent]) error {
				_ = stream.Send(&logsv1.TailLogsEvent{Cursor: "10", Heartbeat: true})
				return stream.Send(&logsv1.TailLogsEvent{Cursor: "20", Log: &logsv1.Log{Id: "l1", Body: "boom"}})
			},
		})
		tracesv1.RegisterTracesServiceServer(s, &fakeTracesServer{
			queryFn: func(context.Context, *tracesv1.QueryTracesRequest) (*tracesv1.QueryTracesResponse, error) {
				return &tracesv1.QueryTracesResponse{
					Results:  []*tracesv1.Trace{{TraceId: "t1", StartMs: 1000, DurationMs: 12.5, RootService: "api"}},
					PageInfo: &commonv1.PageInfo{Limit: 20},
				}, nil
			},
			tailFn: func(_ *tracesv1.TailTracesRequest, stream grpc.ServerStreamingServer[tracesv1.TailTracesEvent]) error {
				return stream.Send(&tracesv1.TailTracesEvent{Cursor: "99", Trace: &tracesv1.Trace{TraceId: "t2", StartMs: 99}})
			},
		})
	})

	logs, err := c.LogsByTrace(context.Background(), "abc123", 1000, 2000, 100)
	if err != nil || len(logs) != 1 || logs[0].Body != "hello" {
		t.Fatalf("LogsByTrace: %v %+v", err, logs)
	}
	var gotLogs []Log
	cur, err := c.TailLogs(context.Background(), dsl.LogFilters{}, "", 1000, func(l Log, _ string) error {
		gotLogs = append(gotLogs, l)
		return nil
	})
	if err != nil || cur != "20" || len(gotLogs) != 1 || gotLogs[0].ID != "l1" {
		t.Fatalf("TailLogs: cur=%q err=%v logs=%+v", cur, err, gotLogs)
	}
	traces, err := c.SearchTraces(context.Background(), TracesQueryRequest{StartMs: 1, EndMs: 2, Limit: 20})
	if err != nil || len(traces.Results) != 1 || traces.Results[0].DurationMs != 12.5 {
		t.Fatalf("SearchTraces: %v %+v", err, traces)
	}
	var gotTraces []Trace
	tcur, err := c.TailTraces(context.Background(), dsl.TraceFilters{}, "", 1000, func(tr Trace, _ string) error {
		gotTraces = append(gotTraces, tr)
		return nil
	})
	if err != nil || tcur != "99" || len(gotTraces) != 1 || gotTraces[0].TraceID != "t2" {
		t.Fatalf("TailTraces: cur=%q err=%v traces=%+v", tcur, err, gotTraces)
	}
}

func TestDashboardsFieldMaskAndExportImport(t *testing.T) {
	specRaw, err := os.ReadFile("testdata/widget.json")
	if err != nil {
		t.Fatal(err)
	}
	var specMap map[string]any
	if err := json.Unmarshal(specRaw, &specMap); err != nil {
		t.Fatal(err)
	}
	spec, err := structpb.NewStruct(specMap)
	if err != nil {
		t.Fatal(err)
	}
	var gotMask []string
	var created *dashboardsv1.CreatePageRequest
	c := newTestClient(t, func(s *grpc.Server) {
		dashboardsv1.RegisterDashboardsServiceServer(s, &fakeDashboardsServer{
			listFn: func(_ context.Context, req *dashboardsv1.ListPagesRequest) (*dashboardsv1.ListPagesResponse, error) {
				return &dashboardsv1.ListPagesResponse{
					Results:  []*dashboardsv1.DashboardPage{{Id: 4, Name: "API", IconColor: "blue", IsFavorite: true}},
					Total:    2,
					PageInfo: &commonv1.PageInfo{Limit: 1, HasMore: true, NextCursor: "second"},
				}, nil
			},
			getFn: func(context.Context, *dashboardsv1.GetPageRequest) (*dashboardsv1.DashboardPageDetail, error) {
				return &dashboardsv1.DashboardPageDetail{
					Page:    &dashboardsv1.DashboardPage{Id: 7, Name: "old"},
					Widgets: []*dashboardsv1.DashboardWidget{{Id: 2, Spec: spec, Position: 4}},
				}, nil
			},
			createFn: func(_ context.Context, req *dashboardsv1.CreatePageRequest) (*dashboardsv1.DashboardPage, error) {
				created = req
				return &dashboardsv1.DashboardPage{Id: 8, Name: req.Name}, nil
			},
			updateFn: func(_ context.Context, req *dashboardsv1.UpdatePageRequest) (*dashboardsv1.DashboardPage, error) {
				gotMask = req.GetUpdateMask().GetPaths()
				return &dashboardsv1.DashboardPage{Id: req.Id}, nil
			},
		})
	})

	pages, err := c.ListDashboards(t.Context(), "", "", false, 1, "first")
	if err != nil || pages.PageInfo.NextCursor != "second" || *pages.Total != 2 || !pages.Results[0].IsFavorite {
		t.Fatalf("ListDashboards: %v %+v", err, pages)
	}
	desc := ""
	fav := false
	if _, err := c.UpdateDashboard(t.Context(), 7, UpdatePageRequest{Description: &desc, IsFavorite: &fav}); err != nil {
		t.Fatal(err)
	}
	if strings.Join(gotMask, ",") != "description,is_favorite" {
		t.Fatalf("update_mask = %v, want [description is_favorite]", gotMask)
	}
	export, err := c.ExportDashboard(t.Context(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.CreateDashboard(t.Context(), export.ImportRequest("copy")); err != nil {
		t.Fatal(err)
	}
	if created.Name != "copy" || len(created.Widgets) != 1 || created.Widgets[0].Position != 4 {
		t.Fatalf("created = %+v", created)
	}
}

func TestMonitorsMuteListAndWatch(t *testing.T) {
	var gotDuration int32
	c := newTestClient(t, func(s *grpc.Server) {
		monitorsv1.RegisterMonitorsServiceServer(s, &fakeMonitorsServer{
			listFn: func(_ context.Context, req *monitorsv1.ListMonitorsRequest) (*monitorsv1.ListMonitorsResponse, error) {
				if strings.Join(req.Statuses, ",") != "alert,warn" || req.Cursor != "first" {
					t.Errorf("unexpected req: %+v", req)
				}
				return &monitorsv1.ListMonitorsResponse{
					Results:  []*monitorsv1.Monitor{{Id: 1}},
					Counts:   &monitorsv1.StatusCounts{Alert: 2},
					PageInfo: &commonv1.PageInfo{Limit: 1, HasMore: true, NextCursor: "second"},
				}, nil
			},
			muteFn: func(_ context.Context, req *monitorsv1.MuteMonitorRequest) (*commonv1.OKResponse, error) {
				gotDuration = req.DurationSec
				return &commonv1.OKResponse{Ok: true}, nil
			},
			watchFn: func(_ *monitorsv1.WatchMonitorEventsRequest, stream grpc.ServerStreamingServer[monitorsv1.WatchMonitorEventsResponse]) error {
				return stream.Send(&monitorsv1.WatchMonitorEventsResponse{
					CursorMs: 555,
					Event:    &monitorsv1.MonitorEvent{Id: 3, MonitorId: 7, MonitorName: "err-rate", Kind: "triggered"},
				})
			},
		})
	})

	if err := c.MuteMonitor(context.Background(), 7, 3600); err != nil || gotDuration != 3600 {
		t.Fatalf("MuteMonitor: err=%v duration=%d", err, gotDuration)
	}
	monitors, err := c.ListMonitors(t.Context(), "triggered", "", "", "", nil, 1, "first")
	if err != nil || monitors.PageInfo.NextCursor != "second" || monitors.Counts["alert"] != 2 {
		t.Fatalf("ListMonitors: %v %+v", err, monitors)
	}
	var events []MonitorEvent
	cur, err := c.WatchMonitorEvents(t.Context(), nil, 0, 1000, func(ev MonitorEvent, _ int64) error {
		events = append(events, ev)
		return nil
	})
	if err != nil || cur != 555 || len(events) != 1 || events[0].MonitorName != "err-rate" {
		t.Fatalf("WatchMonitorEvents: cur=%d err=%v events=%+v", cur, err, events)
	}
}
