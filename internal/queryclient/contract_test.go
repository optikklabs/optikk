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
		_, full, ok := strings.Cut(entry, " ")
		if !ok {
			continue
		}
		trimmed := strings.TrimSuffix(strings.TrimPrefix(full, "/api"), "/")
		routePaths = append(routePaths, trimmed)
		exact[trimmed] = struct{}{}
	}

	re := regexp.MustCompile(`"(/v1/[a-zA-Z0-9_./:%-]*)(?:\?[^"]*)?"`)
	dirs := []string{
		filepath.Join("..", "..", "cmd"),
		".",
		filepath.Join("..", "apiclient"),
	}

	checked := 0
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
	if checked == 0 {
		t.Fatal("expected to verify at least one /v1/... path literal")
	}
}

func matchesContractRoute(lit string, exact map[string]struct{}, all []string) bool {
	if _, ok := exact[strings.TrimSuffix(lit, "/")]; ok {
		return true
	}
	// Concatenated prefix like "/v1/llm/datasets/" or "/v1/spans/red/"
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
	samples := []string{
		"@env:prod",
		"-@env:prod",
		"@env:*",
		"-@env:*",
		"@env:*prod*",
		"@latency:>100",
		"@latency:>=100",
		"@latency:<100",
		"@latency:<=100",
		"@route:/^/api/",
	}
	for _, q := range samples {
		res := dsl.Parse(q, dsl.TraceKnownFields)
		if len(res.Errors) > 0 {
			t.Errorf("dsl.Parse(%q) unexpectedly errored: %v", q, res.Errors)
			continue
		}
		for _, f := range res.Filters {
			if !strings.HasPrefix(f.Field, "@") {
				continue
			}
			op := string(f.Op)
			if !slices.Contains(c.ValidAttrOps, op) {
				t.Errorf("dsl.Parse(%q) emitted op %q, not in query ValidAttrOps %v", q, op, c.ValidAttrOps)
			}
		}
	}
}
