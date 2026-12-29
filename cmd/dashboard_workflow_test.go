package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDashboardWorkflow(t *testing.T) {
	isolateHome(t)
	t.Setenv("OPTIKK_TOKEN", "test")
	code, link := runCLI(t, "dashboards", "url", "7", "--from", "1h")
	if code != 0 || !strings.HasSuffix(strings.TrimSpace(link), "/dashboards/7?from=now-1h&to=now") {
		t.Fatal(code, link)
	}
	code, patch := runCLI(t, "--agent", "dashboards", "update", "7", "--description=", "--tags=", "--favorite=false", "--dry-run")
	var preview struct{ Body map[string]any }
	if code != 0 || json.Unmarshal([]byte(patch), &preview) != nil || len(preview.Body) != 3 || preview.Body["description"] != "" || preview.Body["isFavorite"] != false || fmt.Sprint(preview.Body["tags"]) != "[]" {
		t.Fatal(code, patch)
	}
	spec, err := os.ReadFile("../internal/queryclient/testdata/widget.json")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "dashboard.json")
	if err = os.WriteFile(file, fmt.Appendf(nil, `{"page":{"name":"old"},"widgets":[{"id":2,"spec":%s,"position":4}]}`, spec), 0o600); err != nil {
		t.Fatal(err)
	}
	code, body := runCLI(t, "--agent", "dashboards", "import", "-f", file, "--name", "copy", "--dry-run")
	var plan struct{ Body map[string]any }
	if code != 0 || json.Unmarshal([]byte(body), &plan) != nil || plan.Body["name"] != "copy" || plan.Body["widgets"] == nil || len(plan.Body) != 3 {
		t.Fatal(code, body)
	}
	for _, invalid := range []string{`{"widgets":[]}`, `{"page":{"name":"old"}}`} {
		if err := os.WriteFile(file, []byte(invalid), 0o600); err != nil {
			t.Fatal(err)
		}
		if code, _ := runCLI(t, "dashboards", "import", "-f", file, "--name", "copy", "--dry-run"); code == 0 {
			t.Fatalf("name override accepted incomplete export: %s", invalid)
		}
	}
}
