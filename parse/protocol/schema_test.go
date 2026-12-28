package protocol

import (
	"strings"
	"testing"
)

func TestValidateSchemaNilDataIsTreatedAsNull(t *testing.T) {
	schema, message := ParseJSON(`{"type":"string"}`)
	if message != "" {
		t.Fatal(message)
	}
	failures := ValidateSchema(schema, nil, nil, nil, "$", 0)
	if len(failures) != 1 || !strings.Contains(failures[0].Message, "expected type string") {
		t.Fatalf("failures: %#v", failures)
	}
	if !matchesOne("null", nil) || matchesOne("string", nil) {
		t.Fatal("nil node must only match null")
	}
}
