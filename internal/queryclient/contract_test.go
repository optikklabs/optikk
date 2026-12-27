package queryclient

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/optikklabs/optikk/internal/dsl"
)

type apiContract struct {
	Routes       []string `json:"routes"`
	ValidAttrOps []string `json:"validAttrOps"`
}

func loadContract(t *testing.T) apiContract {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "contract.json"))
	if err != nil {
		t.Fatalf("read testdata/contract.json: %v", err)
	}
	var c apiContract
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatalf("unmarshal testdata/contract.json: %v", err)
	}
	return c
}

// TestContractRoutesMatchQuery verifies every /v1/... path literal referenced
// across optikk matches a route (or parameterized route prefix) exported by
// query's contract.json snapshot.
func TestContractRoutesMatchQuery(t *testing.T) {
	c := loadContract(t)

	routePaths := make([]string, 0, len(c.Routes))
	exact := map[string]struct{}{}
	for _, entry := range c.Routes {
		method, full, ok := strings.Cut(entry, " ")
		if !ok {
			continue
		}
		trimmed := strings.TrimSuffix(strings.TrimPrefix(full, "/api"), "/")
		routePaths = append(routePaths, trimmed, method+" "+trimmed)
		exact[method+" "+trimmed] = struct{}{}
		exact[trimmed] = struct{}{}
	}

	re := regexp.MustCompile(`"(/v1/[a-zA-Z0-9_./:%-]*)(?:\?[^"]*)?"`)
	dirs := []string{
		filepath.Join("..", "..", "cmd"),
		".",
		filepath.Join("..", "apiclient"),
	}

	methods := regexp.MustCompile(`\.do\(ctx, "(GET|POST|PATCH|PUT|DELETE)", "(/v1/[^"?]+)|path := (?:fmt.Sprintf\()?"(/v1/[^"?]+)[^\x7d]*?\.do\(ctx, "(GET|POST|PATCH|PUT|DELETE)", path`)
	checked := 0
	checkedMethods := 0
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("readdir %s: %v", dir, err)
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			src, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				t.Fatalf("read %s/%s: %v", dir, e.Name(), err)
			}
			for _, m := range methods.FindAllStringSubmatch(string(src), -1) {
				method, path := m[1]+m[4], m[2]+m[3]
				if !matchesContractRoute(method+" "+path, exact, routePaths) {
					t.Errorf("unknown method/path %s %s", method, path)
				}
				checkedMethods++
			}
			for _, m := range re.FindAllStringSubmatch(string(src), -1) {
				lit := m[1]
				// Ignore non-API help strings/examples that omit the path suffix.
				if strings.Contains(lit, "...") {
					continue
				}
				checked++
				if matchesContractRoute(lit, exact, routePaths) {
					continue
				}
				t.Errorf("%s/%s references %q, which matches no route in contract.json", dir, e.Name(), lit)
			}
		}
	}
	if checked == 0 || checkedMethods == 0 {
		t.Fatal("expected to verify at least one /v1/... path literal")
	}
}

func matchesContractRoute(lit string, exact map[string]struct{}, all []string) bool {
	if _, ok := exact[strings.TrimSuffix(lit, "/")]; ok {
		return true
	}
	// Concatenated prefix like "/v1/llm/traces/" or "/v1/spans/red/"
	if strings.HasSuffix(lit, "/") {
		for _, rt := range all {
			if strings.HasPrefix(rt, lit) {
				return true
			}
		}
	}
	// Dynamic format string like "/v1/monitors/%d" or "/v1/monitors/%d/mute"
	if strings.Contains(lit, "%") {
		reStr := "^" + regexp.QuoteMeta(lit) + "$"
		reStr = strings.ReplaceAll(reStr, "%d", `\{[^}]+\}`)
		reStr = strings.ReplaceAll(reStr, "%s", `\{[^}]+\}`)
		pat, err := regexp.Compile(reStr)
		if err == nil {
			for _, rt := range all {
				if pat.MatchString(rt) {
					return true
				}
			}
		}
	}
	return false
}

// TestContractAttrOpsMatchQuery asserts every @attr operator produced by
// internal/dsl is accepted by query/internal/shared/filterutil.ValidAttrOps.
func TestContractAttrOpsMatchQuery(t *testing.T) {
	c := loadContract(t)
	samples := []struct {
		query  string
		wantOp dsl.FilterOp
		want   string
	}{
		{"@env:prod", dsl.OpEq, "prod"},
		{"-@env:prod", dsl.OpNeq, "prod"},
		{"@env:*", dsl.OpExists, ""},
		{"-@env:*", dsl.OpNotExists, ""},
		{"@env:*prod*", dsl.OpContains, "prod"},
		{"@latency:>100", dsl.OpGt, "100"},
		{"@latency:>=100", dsl.OpGte, "100"},
		{"@latency:<100", dsl.OpLt, "100"},
		{"@latency:<=100", dsl.OpLte, "100"},
		{`@route:/^\/api/`, dsl.OpRegex, "^/api"},
	}
	for _, s := range samples {
		res := dsl.Parse(s.query, dsl.TraceKnownFields)
		if len(res.Errors) > 0 || len(res.Filters) != 1 {
			t.Errorf("dsl.Parse(%q) = %+v", s.query, res)
			continue
		}
		f := res.Filters[0]
		if f.Op != s.wantOp || f.Value != s.want {
			t.Errorf("dsl.Parse(%q) = {Op:%q Value:%q}, want {Op:%q Value:%q}", s.query, f.Op, f.Value, s.wantOp, s.want)
		}
		if !slices.Contains(c.ValidAttrOps, string(f.Op)) {
			t.Errorf("dsl.Parse(%q) emitted op %q, not in query ValidAttrOps %v", s.query, f.Op, c.ValidAttrOps)
		}
	}
}

func TestWireContract(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "wire.json"))
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		Scores []struct {
			Mean, TrueRate *float64
			Categories     map[string]uint64
		}
		Error   ErrorLatestOccurrence
		Service ServiceREDMetric
		Host    Host
		Log     Log
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	if len(wire.Scores) != 3 || wire.Scores[0].Mean == nil || *wire.Scores[0].Mean != 3 || wire.Scores[1].TrueRate == nil || *wire.Scores[1].TrueRate != 0.5 || wire.Scores[2].Mean != nil || wire.Scores[2].Categories["good"] != 1 {
		t.Fatal(wire.Scores)
	}
	if wire.Error.HTTPStatus == nil || *wire.Error.HTTPStatus != 503 || wire.Error.TimestampMs != 1700000000123 {
		t.Error(wire.Error)
	}
	if wire.Service.P50Ms != nil || wire.Service.P95Ms == nil || *wire.Service.P95Ms != 12.5 {
		t.Error(wire.Service)
	}
	h := wire.Host
	if h.CPU != nil || h.Mem == nil || *h.Mem != 0 || h.LastSeenMs == nil || *h.LastSeenMs != 1700000000123 {
		t.Error(h)
	}
	l := wire.Log
	if l.TimestampMs != 1700000000123 || l.SeverityBucket != 4 || !l.AttributesBool["ok"] || l.AttributesNumber["n"] != 1.5 || l.AttributesString["key"] != "value" {
		t.Error(l)
	}
}
