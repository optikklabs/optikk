package dsl

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	commonv1 "github.com/optikklabs/proto/gen/go/optikk/query/common/v1"
	"github.com/optikklabs/optikk/v2/internal/grpcx"
)

func TestTraceFilterContract(t *testing.T) {
	data, err := os.ReadFile("testdata/trace-filters.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input    string
		Expected map[string]any
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Input, func(t *testing.T) {
			parsed := Parse(tc.Input, TraceKnownFields)
			if tc.Expected == nil {
				if len(parsed.Errors) == 0 {
					t.Fatal("accepted invalid input")
				}
				return
			}
			if len(parsed.Errors) > 0 {
				t.Fatal(parsed.Errors)
			}
			raw, err := json.Marshal(MapToTraceFilters(parsed.Filters))
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.Expected) {
				t.Fatalf("got %v, want %v", got, tc.Expected)
			}
		})
	}
}

func TestAttrFilterOpsMapToProto(t *testing.T) {
	ops := []FilterOp{OpEq, OpNeq, OpContains, OpRegex, OpGt, OpGte, OpLt, OpLte, OpExists, OpNotExists}
	for _, op := range ops {
		if !isValidAttrOp(op) {
			t.Errorf("expected %q to be valid attr op", op)
		}
		if got := grpcx.FilterOpFromString(string(op)); got == commonv1.FilterOp_FILTER_OP_UNSPECIFIED {
			t.Errorf("FilterOpFromString(%q) returned UNSPECIFIED", op)
		}
	}
}
