package cmd

import (
	"bytes"
	"github.com/optikklabs/optikk/v2/internal/output"
	"github.com/optikklabs/optikk/v2/internal/queryclient"
	"go.yaml.in/yaml/v3"
	"strings"
	"testing"
)

func TestPageOutput(t *testing.T) {
	page := &queryclient.Page[queryclient.Trace]{Results: []queryclient.Trace{{TraceID: "abc", StartMs: 42}}, PageInfo: queryclient.PageInfo{HasMore: true, NextCursor: "cursor", Limit: 1}}
	for _, format := range []output.Format{output.FormatJSON, output.FormatYAML, output.FormatTable} {
		var buf, stderr bytes.Buffer
		out := output.New(format, &buf)
		out.Err = &stderr
		if format != output.FormatTable {
			out.Fields = []string{"traceId"}
		}
		err := writePage(out, []string{"TRACE"}, page, func(tr queryclient.Trace) []string { return []string{tr.TraceID} })
		if err != nil {
			t.Fatal(err)
		}
		if format == output.FormatTable {
			if !strings.Contains(stderr.String(), "--cursor cursor") {
				t.Fatal(stderr.String())
			}
			continue
		}
		var value map[string]any
		if err := yaml.Unmarshal(buf.Bytes(), &value); err != nil {
			t.Fatal(err)
		}
		if value["pageInfo"].(map[string]any)["nextCursor"] != "cursor" || !strings.Contains(buf.String(), "traceId") || strings.Contains(buf.String(), "startMs") {
			t.Fatal(buf.String())
		}
	}
}
