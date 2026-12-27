package dsl

import (
	"strconv"
	"strings"
)

// TraceFilters mirrors query/internal/shared/spanfilter.Filters for use
// by the CLI. We duplicate the struct to avoid importing the query module
// (which pulls in ClickHouse).
type TraceFilters struct {
	Services      []string     `json:"services,omitempty"`
	Operations    []string     `json:"operations,omitempty"`
	SpanKinds     []string     `json:"spanKinds,omitempty"`
	HTTPMethods   []string     `json:"httpMethods,omitempty"`
	HTTPStatuses  []string     `json:"httpStatuses,omitempty"`
	Statuses      []string     `json:"statuses,omitempty"`
	Environments  []string     `json:"environments,omitempty"`
	PeerServices  []string     `json:"peerServices,omitempty"`
	ExceptionType []string     `json:"exceptionTypes,omitempty"`
	TraceID       string       `json:"traceId,omitempty"`
	MinDurationMs *float64     `json:"minDurationMs,omitempty"`
	MaxDurationMs *float64     `json:"maxDurationMs,omitempty"`
	HasError      *bool        `json:"hasError,omitempty"`
	Search        string       `json:"search,omitempty"`
	Attributes    []AttrFilter `json:"attributes,omitempty"`

	ExcludeServices []string `json:"excludeServices,omitempty"`
	ExcludeStatuses []string `json:"excludeStatuses,omitempty"`
}

// LogFilters mirrors query/internal/modules/logs/filter.Filters.
type LogFilters struct {
	Services     []string     `json:"services,omitempty"`
	Hosts        []string     `json:"hosts,omitempty"`
	Pods         []string     `json:"pods,omitempty"`
	Containers   []string     `json:"containers,omitempty"`
	Environments []string     `json:"environments,omitempty"`
	Severities   []string     `json:"severities,omitempty"`
	TraceID      string       `json:"traceId,omitempty"`
	SpanID       string       `json:"spanId,omitempty"`
	Search       string       `json:"search,omitempty"`
	Attributes   []AttrFilter `json:"attributes,omitempty"`

	ExcludeServices   []string `json:"excludeServices,omitempty"`
	ExcludeHosts      []string `json:"excludeHosts,omitempty"`
	ExcludeSeverities []string `json:"excludeSeverities,omitempty"`
}

// AttrFilter is a custom attribute filter (@ prefixed fields).
type AttrFilter struct {
	Key   string `json:"key"`
	Op    string `json:"op,omitempty"`
	Value string `json:"value"`
}

// MapToTraceFilters converts parsed DSL filters to the traces API request shape.
func MapToTraceFilters(filters []Filter) TraceFilters {
	var tf TraceFilters
	for _, f := range filters {
		// Custom attribute filter.
		if strings.HasPrefix(f.Field, "@") {
			tf.Attributes = append(tf.Attributes, AttrFilter{
				Key:   f.Field[1:],
				Op:    string(f.Op),
				Value: f.Value,
			})
			continue
		}

		switch f.Field {
		case "search":
			tf.Search = appendSearch(tf.Search, f.Value)
		case "service":
			mapStringFilter(f, &tf.Services, &tf.ExcludeServices)
		case "operation":
			addStrings(&tf.Operations, f)
		case "span_kind":
			addStrings(&tf.SpanKinds, f)
		case "http_method":
			addStrings(&tf.HTTPMethods, f)
		case "http_status":
			addStrings(&tf.HTTPStatuses, f)
		case "status":
			mapStringFilter(f, &tf.Statuses, &tf.ExcludeStatuses)
		case "environment":
			addStrings(&tf.Environments, f)
		case "peer_service":
			addStrings(&tf.PeerServices, f)
		case "exception_type":
			addStrings(&tf.ExceptionType, f)
		case "trace_id":
			tf.TraceID = f.Value
		case "duration_ms":
			ms, _ := strconv.ParseFloat(f.Value, 64)
			switch f.Op {
			case OpGte, OpGt:
				if f.Op == OpGt {
					ms += 1e-6
				}
				tf.MinDurationMs = &ms
			case OpLte, OpLt:
				if f.Op == OpLt {
					ms -= 1e-6
				}
				tf.MaxDurationMs = &ms
			case OpEq:
				tf.MinDurationMs = &ms
				tf.MaxDurationMs = &ms
			}
		case "has_error":
			b := strings.EqualFold(f.Value, "true") || f.Value == "1"
			if f.Op == OpNeq {
				b = !b
			}
			tf.HasError = &b
		}
	}
	return tf
}

// MapToLogFilters converts parsed DSL filters to the logs API request shape.
func MapToLogFilters(filters []Filter) LogFilters {
	var lf LogFilters
	for _, f := range filters {
		if strings.HasPrefix(f.Field, "@") {
			lf.Attributes = append(lf.Attributes, AttrFilter{
				Key:   f.Field[1:],
				Op:    string(f.Op),
				Value: f.Value,
			})
			continue
		}

		switch f.Field {
		case "search":
			lf.Search = appendSearch(lf.Search, f.Value)
		case "service":
			mapStringFilter(f, &lf.Services, &lf.ExcludeServices)
		case "severity_text":
			mapStringFilter(f, &lf.Severities, &lf.ExcludeSeverities)
		case "host":
			mapStringFilter(f, &lf.Hosts, &lf.ExcludeHosts)
		case "pod":
			addStrings(&lf.Pods, f)
		case "container":
			addStrings(&lf.Containers, f)
		case "environment":
			addStrings(&lf.Environments, f)
		case "trace_id":
			lf.TraceID = f.Value
		case "span_id":
			lf.SpanID = f.Value
		case "body":
			lf.Search = appendSearch(lf.Search, f.Value)
		}
	}
	return lf
}

// --- helpers ---

func appendSearch(existing, val string) string {
	if existing == "" {
		return val
	}
	return existing + " " + val
}

func addStrings(target *[]string, f Filter) {
	*target = append(*target, splitValues(f)...)
}

func mapStringFilter(f Filter, include, exclude *[]string) {
	vals := splitValues(f)
	switch f.Op {
	case OpNeq, OpNotIn, OpNotContains:
		*exclude = append(*exclude, vals...)
	default:
		*include = append(*include, vals...)
	}
}

func splitValues(f Filter) []string {
	switch f.Op {
	case OpIn, OpNotIn:
		return strings.Split(f.Value, ",")
	default:
		return []string{f.Value}
	}
}
