package queryclient

import (
	"context"
	"errors"
	"io"

	monitorsv1 "github.com/optikklabs/proto/gen/go/optikk/query/monitors/v1"
	"github.com/optikklabs/optikk/v2/internal/clierr"
)

type ScopeTag struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type MonitorScope struct {
	Tags []ScopeTag `json:"tags,omitempty"`
}

type MetricMonitorQuery struct {
	Metric      string `json:"metric"`
	Aggregation string `json:"aggregation"`
	WindowSec   int    `json:"windowSec"`
}

type APMMonitorQuery struct {
	Service   string `json:"service"`
	Resource  string `json:"resource,omitempty"`
	Track     string `json:"track"`
	WindowSec int    `json:"windowSec"`
}

type LogMonitorQuery struct {
	Query     string `json:"query"`
	WindowSec int    `json:"windowSec"`
}

type MonitorQuery struct {
	Metric *MetricMonitorQuery `json:"metric,omitempty"`
	APM    *APMMonitorQuery    `json:"apm,omitempty"`
	Log    *LogMonitorQuery    `json:"log,omitempty"`
}

type MonitorConditions struct {
	Comparator        string   `json:"comparator"`
	AlertThreshold    *float64 `json:"alertThreshold,omitempty"`
	WarnThreshold     *float64 `json:"warnThreshold,omitempty"`
	RecoveryThreshold *float64 `json:"recoveryThreshold,omitempty"`
	NoDataAfterSec    int      `json:"noDataAfterSec"`
	NoDataAs          string   `json:"noDataAs"`
	MinSample         *int     `json:"minSample,omitempty"`
}

type NotifyTargets struct {
	ChannelIDs []int64 `json:"channelIds"`
}

type MonitorSpec struct {
	Name             string            `json:"name"`
	Type             string            `json:"type"`
	Priority         string            `json:"priority"`
	Scope            MonitorScope      `json:"scope"`
	Query            MonitorQuery      `json:"query"`
	Conditions       MonitorConditions `json:"conditions"`
	Notify           NotifyTargets     `json:"notify"`
	MessageBody      string            `json:"messageBody,omitempty"`
	RunbookURL       string            `json:"runbookUrl,omitempty"`
	Tags             []string          `json:"tags,omitempty"`
	EvalEverySec     int               `json:"evalEverySec"`
	RenotifyEverySec *int              `json:"renotifyEverySec,omitempty"`
}

type Monitor struct {
	ID                int64             `json:"id"`
	Name              string            `json:"name"`
	Type              string            `json:"type"`
	Priority          string            `json:"priority"`
	Status            string            `json:"status"`
	CurrentValue      *float64          `json:"currentValue"`
	Scope             MonitorScope      `json:"scope"`
	Query             MonitorQuery      `json:"query"`
	Conditions        MonitorConditions `json:"conditions"`
	Notify            NotifyTargets     `json:"notify"`
	MessageBody       string            `json:"messageBody"`
	RunbookURL        string            `json:"runbookUrl"`
	Tags              []string          `json:"tags"`
	EvalEverySec      int               `json:"evalEverySec"`
	RenotifyEverySec  *int              `json:"renotifyEverySec"`
	MutedUntilMs      *int64            `json:"mutedUntilMs"`
	Active            bool              `json:"active"`
	AckedByUserID     *int64            `json:"ackedByUserId"`
	AckedAtMs         *int64            `json:"ackedAtMs"`
	LastEvaluatedAtMs *int64            `json:"lastEvaluatedAtMs"`
	TriggeredAtMs     *int64            `json:"triggeredAtMs"`
	CreatedAtMs       int64             `json:"createdAtMs"`
	UpdatedAtMs       *int64            `json:"updatedAtMs"`
}

type MonitorEvent struct {
	ID          int64    `json:"id"`
	MonitorID   int64    `json:"monitorId"`
	MonitorName string   `json:"monitorName"`
	Kind        string   `json:"kind"`
	Value       *float64 `json:"value"`
	Threshold   *float64 `json:"threshold"`
	PeakValue   *float64 `json:"peakValue"`
	ResolvedBy  string   `json:"resolvedBy"`
	Note        string   `json:"note"`
	StartedAtMs int64    `json:"startedAtMs"`
	EndedAtMs   *int64   `json:"endedAtMs"`
}

func toProtoMonitorSpec(s MonitorSpec) *monitorsv1.MonitorSpec {
	var scope *monitorsv1.MonitorScope
	if len(s.Scope.Tags) > 0 {
		tags := make([]*monitorsv1.ScopeTag, len(s.Scope.Tags))
		for i, t := range s.Scope.Tags {
			tags[i] = &monitorsv1.ScopeTag{Key: t.Key, Value: t.Value}
		}
		scope = &monitorsv1.MonitorScope{Tags: tags}
	}
	pq := &monitorsv1.MonitorQuery{}
	if s.Query.Metric != nil {
		pq.Metric = &monitorsv1.MetricMonitorQuery{
			Metric:      s.Query.Metric.Metric,
			Aggregation: s.Query.Metric.Aggregation,
			WindowSec:   int32(s.Query.Metric.WindowSec),
		}
	}
	if s.Query.APM != nil {
		pq.Apm = &monitorsv1.APMMonitorQuery{
			Service:   s.Query.APM.Service,
			Resource:  s.Query.APM.Resource,
			Track:     s.Query.APM.Track,
			WindowSec: int32(s.Query.APM.WindowSec),
		}
	}
	if s.Query.Log != nil {
		pq.Log = &monitorsv1.LogMonitorQuery{
			Query:     s.Query.Log.Query,
			WindowSec: int32(s.Query.Log.WindowSec),
		}
	}
	var minSample *int32
	if s.Conditions.MinSample != nil {
		v := int32(*s.Conditions.MinSample)
		minSample = &v
	}
	var renotify *int32
	if s.RenotifyEverySec != nil {
		v := int32(*s.RenotifyEverySec)
		renotify = &v
	}
	return &monitorsv1.MonitorSpec{
		Name:     s.Name,
		Type:     s.Type,
		Priority: s.Priority,
		Scope:    scope,
		Query:    pq,
		Conditions: &monitorsv1.MonitorConditions{
			Comparator:        s.Conditions.Comparator,
			AlertThreshold:    s.Conditions.AlertThreshold,
			WarnThreshold:     s.Conditions.WarnThreshold,
			RecoveryThreshold: s.Conditions.RecoveryThreshold,
			NoDataAfterSec:    int32(s.Conditions.NoDataAfterSec),
			NoDataAs:          s.Conditions.NoDataAs,
			MinSample:         minSample,
		},
		Notify:           &monitorsv1.NotifyTargets{ChannelIds: s.Notify.ChannelIDs},
		MessageBody:      s.MessageBody,
		RunbookUrl:       s.RunbookURL,
		Tags:             s.Tags,
		EvalEverySec:     int32(s.EvalEverySec),
		RenotifyEverySec: renotify,
	}
}

func fromProtoMonitor(m *monitorsv1.Monitor) Monitor {
	if m == nil {
		return Monitor{}
	}
	var scope MonitorScope
	if m.Scope != nil && len(m.Scope.Tags) > 0 {
		scope.Tags = make([]ScopeTag, len(m.Scope.Tags))
		for i, t := range m.Scope.Tags {
			scope.Tags[i] = ScopeTag{Key: t.Key, Value: t.Value}
		}
	}
	var q MonitorQuery
	if m.Query != nil {
		if m.Query.Metric != nil {
			q.Metric = &MetricMonitorQuery{
				Metric:      m.Query.Metric.Metric,
				Aggregation: m.Query.Metric.Aggregation,
				WindowSec:   int(m.Query.Metric.WindowSec),
			}
		}
		if m.Query.Apm != nil {
			q.APM = &APMMonitorQuery{
				Service:   m.Query.Apm.Service,
				Resource:  m.Query.Apm.Resource,
				Track:     m.Query.Apm.Track,
				WindowSec: int(m.Query.Apm.WindowSec),
			}
		}
		if m.Query.Log != nil {
			q.Log = &LogMonitorQuery{
				Query:     m.Query.Log.Query,
				WindowSec: int(m.Query.Log.WindowSec),
			}
		}
	}
	var cond MonitorConditions
	if m.Conditions != nil {
		var minSample *int
		if m.Conditions.MinSample != nil {
			v := int(*m.Conditions.MinSample)
			minSample = &v
		}
		cond = MonitorConditions{
			Comparator:        m.Conditions.Comparator,
			AlertThreshold:    m.Conditions.AlertThreshold,
			WarnThreshold:     m.Conditions.WarnThreshold,
			RecoveryThreshold: m.Conditions.RecoveryThreshold,
			NoDataAfterSec:    int(m.Conditions.NoDataAfterSec),
			NoDataAs:          m.Conditions.NoDataAs,
			MinSample:         minSample,
		}
	}
	var notify NotifyTargets
	if m.Notify != nil {
		notify.ChannelIDs = m.Notify.ChannelIds
	}
	var renotify *int
	if m.RenotifyEverySec != nil {
		v := int(*m.RenotifyEverySec)
		renotify = &v
	}
	return Monitor{
		ID:                m.Id,
		Name:              m.Name,
		Type:              m.Type,
		Priority:          m.Priority,
		Status:            m.Status,
		CurrentValue:      m.CurrentValue,
		Scope:             scope,
		Query:             q,
		Conditions:        cond,
		Notify:            notify,
		MessageBody:       m.MessageBody,
		RunbookURL:        m.RunbookUrl,
		Tags:              m.Tags,
		EvalEverySec:      int(m.EvalEverySec),
		RenotifyEverySec:  renotify,
		MutedUntilMs:      m.MutedUntilMs,
		Active:            m.Active,
		AckedByUserID:     m.AckedByUserId,
		AckedAtMs:         m.AckedAtMs,
		LastEvaluatedAtMs: m.LastEvaluatedAtMs,
		TriggeredAtMs:     m.TriggeredAtMs,
		CreatedAtMs:       m.CreatedAtMs,
		UpdatedAtMs:       m.UpdatedAtMs,
	}
}

func fromProtoMonitorEvent(e *monitorsv1.MonitorEvent) MonitorEvent {
	if e == nil {
		return MonitorEvent{}
	}
	return MonitorEvent{
		ID:          e.Id,
		MonitorID:   e.MonitorId,
		MonitorName: e.MonitorName,
		Kind:        e.Kind,
		Value:       e.Value,
		Threshold:   e.Threshold,
		PeakValue:   e.PeakValue,
		ResolvedBy:  e.ResolvedBy,
		Note:        e.Note,
		StartedAtMs: e.StartedAtMs,
		EndedAtMs:   e.EndedAtMs,
	}
}

func (c *Client) ListMonitors(ctx context.Context, status, monType, priority, search string, muted *bool, limit int, cursor string) (*Page[Monitor], error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	var statuses []string
	if status == "triggered" {
		statuses = []string{"alert", "warn"}
	} else if status != "" {
		statuses = []string{status}
	}
	resp, err := monitorsv1.NewMonitorsServiceClient(conn).ListMonitors(rctx, &monitorsv1.ListMonitorsRequest{
		Statuses: statuses, Type: monType, Priority: priority, Muted: muted, Search: search, Limit: int32(limit), Cursor: cursor,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "MonitorsService.ListMonitors", err)
	}
	items := make([]Monitor, len(resp.Results))
	for i, m := range resp.Results {
		items[i] = fromProtoMonitor(m)
	}
	var counts map[string]int
	if resp.Counts != nil {
		counts = map[string]int{
			"alert":  int(resp.Counts.Alert),
			"warn":   int(resp.Counts.Warn),
			"ok":     int(resp.Counts.Ok),
			"noData": int(resp.Counts.NoData),
			"muted":  int(resp.Counts.Muted),
			"total":  int(resp.Counts.Total),
		}
	}
	return &Page[Monitor]{Results: items, Counts: counts, PageInfo: fromProtoPageInfo(resp.PageInfo)}, nil
}

func (c *Client) GetMonitor(ctx context.Context, id int64) (*Monitor, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := monitorsv1.NewMonitorsServiceClient(conn).GetMonitor(rctx, &monitorsv1.MonitorIDRequest{Id: id})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "MonitorsService.GetMonitor", err)
	}
	m := fromProtoMonitor(resp)
	return &m, nil
}

func (c *Client) CreateMonitor(ctx context.Context, spec MonitorSpec) (*Monitor, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := monitorsv1.NewMonitorsServiceClient(conn).CreateMonitor(rctx, &monitorsv1.CreateMonitorRequest{Spec: toProtoMonitorSpec(spec)})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "MonitorsService.CreateMonitor", err)
	}
	m := fromProtoMonitor(resp)
	return &m, nil
}

func (c *Client) UpdateMonitor(ctx context.Context, id int64, spec MonitorSpec) (*Monitor, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := monitorsv1.NewMonitorsServiceClient(conn).UpdateMonitor(rctx, &monitorsv1.UpdateMonitorRequest{Id: id, Spec: toProtoMonitorSpec(spec)})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "MonitorsService.UpdateMonitor", err)
	}
	m := fromProtoMonitor(resp)
	return &m, nil
}

func (c *Client) DeleteMonitor(ctx context.Context, id int64) error {
	conn, err := c.ensureConn()
	if err != nil {
		return err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	_, err = monitorsv1.NewMonitorsServiceClient(conn).DeleteMonitor(rctx, &monitorsv1.MonitorIDRequest{Id: id})
	if err != nil {
		return clierr.FromGRPC(c.target, "MonitorsService.DeleteMonitor", err)
	}
	return nil
}

func (c *Client) MuteMonitor(ctx context.Context, id int64, durationSec int) error {
	conn, err := c.ensureConn()
	if err != nil {
		return err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	_, err = monitorsv1.NewMonitorsServiceClient(conn).MuteMonitor(rctx, &monitorsv1.MuteMonitorRequest{Id: id, DurationSec: int32(durationSec)})
	if err != nil {
		return clierr.FromGRPC(c.target, "MonitorsService.MuteMonitor", err)
	}
	return nil
}

func (c *Client) UnmuteMonitor(ctx context.Context, id int64) error {
	conn, err := c.ensureConn()
	if err != nil {
		return err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	_, err = monitorsv1.NewMonitorsServiceClient(conn).UnmuteMonitor(rctx, &monitorsv1.MonitorIDRequest{Id: id})
	if err != nil {
		return clierr.FromGRPC(c.target, "MonitorsService.UnmuteMonitor", err)
	}
	return nil
}

func (c *Client) AckMonitor(ctx context.Context, id int64) error {
	conn, err := c.ensureConn()
	if err != nil {
		return err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	_, err = monitorsv1.NewMonitorsServiceClient(conn).AckMonitor(rctx, &monitorsv1.MonitorIDRequest{Id: id})
	if err != nil {
		return clierr.FromGRPC(c.target, "MonitorsService.AckMonitor", err)
	}
	return nil
}

func (c *Client) TestMonitor(ctx context.Context, id int64) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := monitorsv1.NewMonitorsServiceClient(conn).TestMonitor(rctx, &monitorsv1.MonitorIDRequest{Id: id})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "MonitorsService.TestMonitor", err)
	}
	return resp, nil
}

func (c *Client) ListMonitorEvents(ctx context.Context, id int64, limit int) ([]MonitorEvent, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := monitorsv1.NewMonitorsServiceClient(conn).ListMonitorEvents(rctx, &monitorsv1.ListMonitorEventsRequest{Id: id, Limit: int32(limit)})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "MonitorsService.ListMonitorEvents", err)
	}
	out := make([]MonitorEvent, len(resp.Items))
	for i, e := range resp.Items {
		out[i] = fromProtoMonitorEvent(e)
	}
	return out, nil
}

func (c *Client) MonitorWindow(ctx context.Context, kind string, id, windowMs int64) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	cli := monitorsv1.NewMonitorsServiceClient(conn)
	req := &monitorsv1.MonitorWindowRequest{Id: id, WindowMs: windowMs}
	if kind == "status-timeline" {
		resp, err := cli.GetMonitorStatusTimeline(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "MonitorsService.GetMonitorStatusTimeline", err)
		}
		return resp, nil
	}
	resp, err := cli.GetMonitorSeries(rctx, req)
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "MonitorsService.GetMonitorSeries", err)
	}
	return resp, nil
}

func (c *Client) MonitorActivity(ctx context.Context, sinceMs int64, limit int) ([]MonitorEvent, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := monitorsv1.NewMonitorsServiceClient(conn).GetMonitorActivity(rctx, &monitorsv1.MonitorActivityRequest{SinceMs: sinceMs, Limit: int32(limit)})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "MonitorsService.GetMonitorActivity", err)
	}
	out := make([]MonitorEvent, len(resp.Items))
	for i, e := range resp.Items {
		out[i] = fromProtoMonitorEvent(e)
	}
	return out, nil
}

func (c *Client) WatchMonitorEvents(ctx context.Context, monitorID *int64, sinceMs int64, pollMs int, onEvent func(MonitorEvent, int64) error) (int64, error) {
	conn, own, err := c.streamConn()
	if err != nil {
		return sinceMs, err
	}
	if own {
		defer func() { _ = conn.Close() }()
	}
	stream, err := monitorsv1.NewMonitorsServiceClient(conn).WatchMonitorEvents(ctx, &monitorsv1.WatchMonitorEventsRequest{
		MonitorId: monitorID, SinceMs: sinceMs, PollIntervalMs: int32(pollMs),
	})
	if err != nil {
		return sinceMs, clierr.FromGRPC(c.target, "MonitorsService.WatchMonitorEvents", err)
	}
	cursor := sinceMs
	for {
		ev, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return cursor, nil
		}
		if err != nil {
			return cursor, clierr.FromGRPC(c.target, "MonitorsService.WatchMonitorEvents", err)
		}
		if ev.CursorMs > cursor {
			cursor = ev.CursorMs
		}
		if ev.Heartbeat || ev.Event == nil {
			continue
		}
		if err := onEvent(fromProtoMonitorEvent(ev.Event), cursor); err != nil {
			return cursor, err
		}
	}
}
