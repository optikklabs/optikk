package dsl

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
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
