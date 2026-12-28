package protocol

import "testing"

type countingResolver struct {
	files map[string]string
	reads map[string]int
}

func (r *countingResolver) Read(path string) (string, string, bool) {
	if r.reads == nil {
		r.reads = map[string]int{}
	}
	r.reads[path]++
	content, ok := r.files[path]
	return path, content, ok
}

func (r *countingResolver) Failure() string { return "" }

func TestDiamondImportIsNotACycle(t *testing.T) {
	resolver := mapResolver{
		"b.proto": "import \"d.proto\";\nmessage B { D d = 1; }\n",
		"c.proto": "import \"d.proto\";\nmessage C { D d = 1; }\n",
		"d.proto": "message D { string x = 1; }\n",
	}
	definition := Parse("proto", "a.proto",
		"import \"b.proto\";\nimport \"c.proto\";\nmessage A { B b = 1; C c = 2; }\nservice S { rpc Op (A) returns (A); }",
		Options{}, DefaultLimits(), resolver)
	if !definition.Validation.OK || len(definition.Validation.Warnings) != 0 {
		t.Fatalf("diamond import: %#v", definition.Validation)
	}
}

func TestResolveReadsRepeatedImportOnce(t *testing.T) {
	resolver := &countingResolver{files: map[string]string{
		"defs.json": `{"X":{"type":"string"}}`,
	}}
	definition := Parse("json-schema", "root.json",
		`{"type":"object","properties":{"a":{"$ref":"defs.json#/X"},"b":{"$ref":"defs.json#/X"}}}`,
		Options{}, DefaultLimits(), resolver)
	if !definition.Validation.OK {
		t.Fatalf("definition: %#v", definition.Validation)
	}
	if resolver.reads["defs.json"] != 1 {
		t.Fatalf("repeated $ref read %d times, want 1", resolver.reads["defs.json"])
	}
}

func TestLineLimitAcceptsExactTrailingNewline(t *testing.T) {
	content := "{\n\"type\":\"object\"\n}\n" // 3 lines
	if definition := Parse("json-schema", "x.json", content, Options{}, Limits{MaxLines: 3}, NoResolver{}); !definition.Validation.OK {
		t.Fatalf("exact max_lines rejected: %#v", definition.Validation)
	}
	if definition := Parse("json-schema", "x.json", content, Options{}, Limits{MaxLines: 2}, NoResolver{}); definition.Validation.OK {
		t.Fatal("max_lines exceeded accepted")
	}
}
