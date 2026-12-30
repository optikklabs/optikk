package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/optikklabs/optikk/v2/internal/clierr"
)

func TestShouldColorPrecedence(t *testing.T) {
	var buf bytes.Buffer

	t.Setenv("NO_COLOR", "")
	t.Setenv("FORCE_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	if ShouldColor(&buf, ColorAuto) {
		t.Error("non-TTY auto should disable color")
	}
	if !ShouldColor(&buf, ColorAlways) {
		t.Error("--color=always must force color even on non-TTY")
	}
	t.Setenv("FORCE_COLOR", "1")
	if !ShouldColor(&buf, ColorAuto) {
		t.Error("FORCE_COLOR=1 should enable color in auto mode")
	}
	t.Setenv("NO_COLOR", "1")
	if ShouldColor(&buf, ColorAuto) {
		t.Error("NO_COLOR must override FORCE_COLOR in auto mode")
	}
	if ShouldColor(&buf, ColorNever) {
		t.Error("--color=never must disable color")
	}
	t.Setenv("NO_COLOR", "")
	t.Setenv("FORCE_COLOR", "")
	t.Setenv("TERM", "dumb")
	if ShouldColor(&buf, ColorAuto) {
		t.Error("TERM=dumb must disable color")
	}
}

func TestMsgWritesToStderrAndSuppressesInJSON(t *testing.T) {
	var out, errBuf bytes.Buffer
	w := New(FormatTable, &out)
	w.Err = &errBuf
	w.Msg("✓ Created %d", 7)
	if out.Len() != 0 {
		t.Errorf("Msg wrote to stdout: %q", out.String())
	}
	if !strings.Contains(errBuf.String(), "Created 7") {
		t.Errorf("Msg missing on stderr: %q", errBuf.String())
	}

	errBuf.Reset()
	wj := New(FormatJSON, &out)
	wj.Err = &errBuf
	wj.Msg("hidden")
	if errBuf.Len() != 0 || out.Len() != 0 {
		t.Errorf("Msg should be suppressed in JSON mode, got out=%q err=%q", out.String(), errBuf.String())
	}
}

func TestProjectPreservesInt64AndEnvelopes(t *testing.T) {
	input := map[string]any{
		"results": []map[string]any{
			{"traceId": "abc", "durationMs": json.Number("9007199254740993"), "span": map[string]any{"id": "s1"}, "drop": true},
		},
		"pageInfo": map[string]any{"hasMore": false},
	}

	var out bytes.Buffer
	w := New(FormatJSON, &out)
	w.Fields = []string{"traceId", "durationMs", "span.id"}
	if err := w.WriteJSON(input); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	got := out.String()
	if !strings.Contains(got, "9007199254740993") {
		t.Errorf("int64 precision lost in projection: %s", got)
	}
	if strings.Contains(got, "drop") {
		t.Errorf("unrequested key leaked: %s", got)
	}
	if !strings.Contains(got, `"pageInfo"`) || !strings.Contains(got, `"span.id": "s1"`) {
		t.Errorf("unexpected projected output: %s", got)
	}

	wBad := New(FormatJSON, &bytes.Buffer{})
	wBad.Fields = []string{"nope"}
	if err := wBad.WriteJSON(input); clierr.ExitCode(err) != 2 {
		t.Errorf("unknown --fields exit = %d, want 2 (%v)", clierr.ExitCode(err), err)
	}

	wTable := New(FormatTable, &bytes.Buffer{})
	wTable.Fields = []string{"id"}
	if err := WriteItems(wTable, []string{"ID"}, []map[string]any{{"id": 1}}, func(map[string]any) []string { return []string{"1"} }); clierr.ExitCode(err) != 2 {
		t.Errorf("--fields in table mode exit = %d, want 2 (%v)", clierr.ExitCode(err), err)
	}
}
