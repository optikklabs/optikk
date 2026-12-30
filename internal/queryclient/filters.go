package queryclient

import (
	commonv1 "github.com/optikklabs/proto/gen/go/optikk/query/common/v1"
	logsv1 "github.com/optikklabs/proto/gen/go/optikk/query/logs/v1"
	tracesv1 "github.com/optikklabs/proto/gen/go/optikk/query/traces/v1"
	"github.com/optikklabs/optikk/v2/internal/dsl"
	"github.com/optikklabs/optikk/v2/internal/grpcx"
)

func attrsToProto(items []dsl.AttrFilter) []*commonv1.AttributeFilter {
	if len(items) == 0 {
		return nil
	}
	out := make([]*commonv1.AttributeFilter, len(items))
	for i, af := range items {
		out[i] = &commonv1.AttributeFilter{
			Key:   af.Key,
			Op:    grpcx.FilterOpFromString(string(af.Op)),
			Value: af.Value,
		}
	}
	return out
}

func toProtoTraceFilters(startMs, endMs int64, f dsl.TraceFilters) *tracesv1.TraceFilters {
	return &tracesv1.TraceFilters{
		StartMs:         startMs,
		EndMs:           endMs,
		Services:        f.Services,
		ServiceVersions: f.ServiceVersions,
		Operations:      f.Operations,
		SpanKinds:       f.SpanKinds,
		HttpMethods:     f.HTTPMethods,
		HttpStatuses:    f.HTTPStatuses,
		Statuses:        f.Statuses,
		Environments:    f.Environments,
		PeerServices:    f.PeerServices,
		ExceptionTypes:  f.ExceptionTypes,
		TraceId:         f.TraceID,
		MinDurationMs:   f.MinDurationMs,
		MaxDurationMs:   f.MaxDurationMs,
		HasError:        f.HasError,
		ExcludeServices: f.ExcludeServices,
		ExcludeStatuses: f.ExcludeStatuses,
		Search:          f.Search,
		Attributes:      attrsToProto(f.Attributes),
	}
}

func toProtoLogFilters(startMs, endMs int64, f dsl.LogFilters) *logsv1.LogFilters {
	return &logsv1.LogFilters{
		StartMs:           startMs,
		EndMs:             endMs,
		Services:          f.Services,
		Hosts:             f.Hosts,
		Pods:              f.Pods,
		Containers:        f.Containers,
		Environments:      f.Environments,
		Severities:        f.Severities,
		TraceId:           f.TraceID,
		SpanId:            f.SpanID,
		Search:            f.Search,
		ExcludeServices:   f.ExcludeServices,
		ExcludeHosts:      f.ExcludeHosts,
		ExcludeSeverities: f.ExcludeSeverities,
		Attributes:        attrsToProto(f.Attributes),
	}
}
