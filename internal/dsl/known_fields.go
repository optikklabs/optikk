package dsl

// KnownField describes a scalar field accepted by the DSL parser.
// This is a Go port of web/src/shared/search/dsl/knownFields.ts.
type fieldPolicy uint8

const (
	exact fieldPolicy = iota
	list
	excludable
	duration
	boolean
)

type KnownField struct {
	Key    string
	policy fieldPolicy
}

// FindKnownField returns the field with the given key, or nil.
func FindKnownField(key string, fields []KnownField) *KnownField {
	for i := range fields {
		if fields[i].Key == key {
			return &fields[i]
		}
	}
	return nil
}

// TraceKnownFields mirrors TRACE_KNOWN_FIELDS from the web UI.
var TraceKnownFields = []KnownField{
	{"service", excludable},
	{"service_version", list},
	{"operation", list},
	{"span_kind", list},
	{"http_method", list},
	{"http_status", list},
	{"status", excludable},
	{"environment", list},
	{"peer_service", list},
	{"exception_type", list},
	{"trace_id", exact},
	{"duration_ms", duration},
	{"has_error", boolean},
}

// LogKnownFields mirrors LOG_KNOWN_FIELDS from the web UI.
var LogKnownFields = []KnownField{
	{"service", excludable},
	{"severity_text", excludable},
	{"body", exact},
	{"trace_id", exact},
	{"span_id", exact},
	{"host", excludable},
	{"pod", list},
	{"container", list},
	{"environment", list},
}
