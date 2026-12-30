package queryclient

import (
	"encoding/json"
	"testing"

	tracesv1 "github.com/optikklabs/proto/gen/go/optikk/query/traces/v1"
)

func TestTraceDetailMapNormalizesEmptySlices(t *testing.T) {
	raw, err := json.Marshal(traceDetailMap(&tracesv1.TraceDetail{}))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"spans", "criticalPath", "errorPath", "errors"} {
		if string(got[field]) != "[]" {
			t.Errorf("%s = %s, want []", field, string(got[field]))
		}
	}
}
