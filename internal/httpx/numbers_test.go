package httpx

import (
	"encoding/json"
	"testing"
)

func TestExactDocumentNumbers(t *testing.T) {
	var v any
	if err := decodeData([]byte("9007199254740993"), &v); err != nil || v != json.Number("9007199254740993") {
		t.Fatalf("%v %v", v, err)
	}
}
