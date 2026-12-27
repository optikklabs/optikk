package dsl

import (
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		input string
		want  []Token
	}{
		{
			input: `service:api`,
			want:  []Token{{Kind: TokenKV, Offset: 0, Length: 11, Raw: "service:api", Key: "service", Value: "api"}},
		},
		{
			input: `"connection timeout"`,
			want:  []Token{{Kind: TokenQuoted, Offset: 0, Length: 20, Raw: `"connection timeout"`, Value: "connection timeout"}},
		},
		{
			input: `service:api status:error`,
			want: []Token{
				{Kind: TokenKV, Offset: 0, Length: 11, Raw: "service:api", Key: "service", Value: "api"},
				{Kind: TokenKV, Offset: 12, Length: 12, Raw: "status:error", Key: "status", Value: "error"},
			},
		},
		{
			input: `service:(api OR web)`,
			want:  []Token{{Kind: TokenKV, Offset: 0, Length: 19, Raw: "service:(api OR web)", Key: "service", Value: "(api OR web)"}},
		},
		{
			input: `freetext`,
			want:  []Token{{Kind: TokenBare, Offset: 0, Length: 8, Raw: "freetext"}},
		},
	}
	for _, tt := range tests {
		got := Tokenize(tt.input)
		if len(got) != len(tt.want) {
			t.Errorf("Tokenize(%q): got %d tokens, want %d", tt.input, len(got), len(tt.want))
			continue
		}
		for i := range got {
			if got[i].Kind != tt.want[i].Kind || got[i].Key != tt.want[i].Key || got[i].Value != tt.want[i].Value {
				t.Errorf("Tokenize(%q)[%d] = %+v, want %+v", tt.input, i, got[i], tt.want[i])
			}
		}
	}
}

func TestParseTraceFilters(t *testing.T) {
	tests := []struct {
		name  string
		input string
		check func(ParseResult) string
	}{
		{
			name:  "simple eq",
			input: "service:api",
			check: func(r ParseResult) string {
				if len(r.Errors) > 0 {
					return r.Errors[0].Message
				}
				if len(r.Filters) != 1 || r.Filters[0].Field != "service" || r.Filters[0].Op != OpEq || r.Filters[0].Value != "api" {
					return "unexpected filter"
				}
				return ""
			},
		},
		{
			name:  "negated",
			input: "-service:checkout",
			check: func(r ParseResult) string {
				if len(r.Filters) != 1 || r.Filters[0].Op != OpNeq {
					return "expected neq"
				}
				return ""
			},
		},
		{
			name:  "OR group",
			input: "service:(api OR web)",
			check: func(r ParseResult) string {
				if len(r.Filters) != 1 || r.Filters[0].Op != OpIn || r.Filters[0].Value != "api,web" {
					return "expected in filter with api,web"
				}
				return ""
			},
		},
		{
			name:  "comparison gte",
			input: "duration_ms:>=500",
			check: func(r ParseResult) string {
				if len(r.Filters) != 1 || r.Filters[0].Op != OpGte || r.Filters[0].Value != "500" {
					return "expected gte 500"
				}
				return ""
			},
		},
		{
			name:  "custom attribute",
			input: "@http.route:/api/v1",
			check: func(r ParseResult) string {
				if len(r.Filters) != 1 || r.Filters[0].Field != "@http.route" || r.Filters[0].Value != "/api/v1" {
					return "expected attribute filter"
				}
				return ""
			},
		},
		{
			name:  "attribute exists",
			input: "@env:*",
			check: func(r ParseResult) string {
				if len(r.Errors) > 0 || len(r.Filters) != 1 || r.Filters[0].Op != OpExists || r.Filters[0].Value != "" {
					return "expected exists filter"
				}
				return ""
			},
		},
		{
			name:  "attribute not exists",
			input: "-@env:*",
			check: func(r ParseResult) string {
				if len(r.Errors) > 0 || len(r.Filters) != 1 || r.Filters[0].Op != OpNotExists || r.Filters[0].Value != "" {
					return "expected not_exists filter"
				}
				return ""
			},
		},
		{
			name:  "scalar exists rejected",
			input: "service:*",
			check: func(r ParseResult) string {
				if len(r.Errors) != 1 || len(r.Filters) != 0 {
					return "expected error for scalar :*"
				}
				return ""
			},
		},
		{
			name:  "attribute OR group rejected",
			input: "@env:(prod OR staging)",
			check: func(r ParseResult) string {
				if len(r.Errors) != 1 || len(r.Filters) != 0 {
					return "expected error for @attr OR group"
				}
				return ""
			},
		},
		{
			name:  "negated attribute OR group rejected",
			input: "-@env:(prod OR staging)",
			check: func(r ParseResult) string {
				if len(r.Errors) != 1 || len(r.Filters) != 0 {
					return "expected error for negated @attr OR group"
				}
				return ""
			},
		},
		{
			name:  "quoted free text",
			input: `"connection timeout"`,
			check: func(r ParseResult) string {
				if len(r.Filters) != 1 || r.Filters[0].Field != "search" || r.Filters[0].Value != "connection timeout" {
					return "expected search filter"
				}
				return ""
			},
		},
		{
			name:  "unknown field",
			input: "bogus:value",
			check: func(r ParseResult) string {
				if len(r.Errors) != 1 {
					return "expected 1 error"
				}
				return ""
			},
		},
		{
			name:  "boolean field",
			input: "has_error:true",
			check: func(r ParseResult) string {
				if len(r.Filters) != 1 || r.Filters[0].Field != "has_error" || r.Filters[0].Value != "true" {
					return "expected has_error filter"
				}
				return ""
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input, TraceKnownFields)
			if msg := tt.check(result); msg != "" {
				t.Errorf("Parse(%q): %s — got filters=%+v errors=%+v", tt.input, msg, result.Filters, result.Errors)
			}
		})
	}
}

func TestMapToTraceFilters(t *testing.T) {
	result := Parse("service:api has_error:true duration_ms:>=500 @http.route:/api", TraceKnownFields)
	tf := MapToTraceFilters(result.Filters)
	if len(tf.Services) != 1 || tf.Services[0] != "api" {
		t.Errorf("Services = %v", tf.Services)
	}
	if tf.HasError == nil || !*tf.HasError {
		t.Error("HasError should be true")
	}
	if tf.MinDurationMs == nil || *tf.MinDurationMs != 500 {
		t.Errorf("MinDurationMs = %v, want 500", tf.MinDurationMs)
	}
	if len(tf.Attributes) != 1 || tf.Attributes[0].Key != "http.route" {
		t.Errorf("Attributes = %v", tf.Attributes)
	}
}

func TestMapToLogFilters(t *testing.T) {
	result := Parse("severity_text:ERROR service:api", LogKnownFields)
	lf := MapToLogFilters(result.Filters)
	if len(lf.Severities) != 1 || lf.Severities[0] != "ERROR" {
		t.Errorf("Severities = %v", lf.Severities)
	}
	if len(lf.Services) != 1 || lf.Services[0] != "api" {
		t.Errorf("Services = %v", lf.Services)
	}
}

func TestAttrWildcardAndRegex(t *testing.T) {
	res := Parse(`@route:*checkout* @path:/^\/api/`, TraceKnownFields)
	if len(res.Errors) > 0 || len(res.Filters) != 2 {
		t.Fatalf("unexpected parse result: %+v", res)
	}
	if res.Filters[0].Op != OpContains || res.Filters[0].Value != "checkout" {
		t.Errorf("wildcard filter = %+v, want contains checkout", res.Filters[0])
	}
	if res.Filters[1].Op != OpRegex || res.Filters[1].Value != "^/api" {
		t.Errorf("regex filter = %+v, want regex ^/api", res.Filters[1])
	}
	for _, bad := range []string{"-@env:*prod*", `-@route:/^\/api/`, "service:*api*", "service:/api/", "@route:/[/"} {
		if r := Parse(bad, TraceKnownFields); len(r.Errors) == 0 || len(r.Filters) > 0 {
			t.Errorf("expected error for %q, got %+v", bad, r)
		}
	}
	quoted := Parse(`@route:"*foo*" exception_type:TimeoutError`, TraceKnownFields)
	if len(quoted.Errors) != 0 || len(quoted.Filters) != 2 {
		t.Fatalf("unexpected quoted/exception result: %+v", quoted)
	}
	if quoted.Filters[0].Op != OpEq || quoted.Filters[0].Value != "*foo*" {
		t.Errorf("quoted attr = %+v, want eq *foo*", quoted.Filters[0])
	}
	if quoted.Filters[1].Field != "exception_type" || quoted.Filters[1].Value != "TimeoutError" {
		t.Errorf("exception_type = %+v", quoted.Filters[1])
	}
}

func TestRejectInvalidPredicates(t *testing.T) {
	for _, input := range []string{"duration_ms:NaN", "duration_ms:-1", "duration_ms:<0", "has_error:maybe", "has_error:>1", "-operation:get", "-@size:>5"} {
		if result := Parse(input, TraceKnownFields); len(result.Errors) == 0 || len(result.Filters) > 0 {
			t.Errorf("%s: %+v", input, result)
		}
	}
	parsed := Parse("-service:db duration_ms:>1 duration_ms:<2 -has_error:true", TraceKnownFields)
	got := MapToTraceFilters(parsed.Filters)
	if len(parsed.Errors) != 0 || len(got.Services) != 0 || len(got.ExcludeServices) != 1 || *got.MinDurationMs <= 1 || *got.MaxDurationMs >= 2 || *got.HasError {
		t.Fatal(parsed, got)
	}
}

func TestZeroDurationAndUnsupportedExclusions(t *testing.T) {
	got := MapToTraceFilters(Parse("duration_ms:0", TraceKnownFields).Filters)
	if got.MinDurationMs == nil || *got.MinDurationMs != 0 || got.MaxDurationMs == nil || *got.MaxDurationMs != 0 {
		t.Fatal(got)
	}
	for _, s := range []string{"-environment:prod", "-pod:p"} {
		if len(Parse(s, LogKnownFields).Errors) == 0 {
			t.Error(s)
		}
	}
}
