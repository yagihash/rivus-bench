package truth

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/table"
)

func TestFlowLines(t *testing.T) {
	m := table.Meaning{Flows: []table.Flow{{ID: "if-cond", Implicit: true}, {ID: "if-then"}}}
	src := "void flow_if_then() {\n  p('x');\n  var x = source();\n  sink(x);\n}\nvoid flow_if_cond() {\n  final c = source();\n  if (c > 0) {\n    sink(0);\n  }\n}\nvoid ctrl_1() {\n  final u = source();\n  sink(0);\n}\n"
	got, err := FlowLines("f", "fixture.dart", src, m)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"fixture":"f","flow":false,"func":"ctrl_1","id":"ctrl-1","implicit":false,"sink":"fixture.dart:14:3","source":"fixture.dart:13:13","type":"int"}
{"fixture":"f","flow":true,"func":"flow_if_cond","id":"if-cond","implicit":true,"sink":"fixture.dart:9:5","source":"fixture.dart:7:13","type":"int"}
{"fixture":"f","flow":true,"func":"flow_if_then","id":"if-then","implicit":false,"sink":"fixture.dart:4:3","source":"fixture.dart:3:11","type":"int"}
`
	if string(got) != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if _, err := FlowLines("f", "fixture.dart", strings.Replace(src, "sink(x)", "x", 1), m); err == nil {
		t.Error("a variant without sink() must fail")
	}
}

func TestCheckFlowRows(t *testing.T) {
	ok := `{"fixture":"f","flow":true,"func":"a","id":"a","implicit":false,"sink":"s","source":"s","type":"int"}` + "\n" + `{"fixture":"f","flow":true,"func":"a","id":"a","implicit":false,"sink":"s","source":"s","type":"string"}` + "\n"
	if err := CheckFlowRows("f.flow.jsonl", []byte(ok)); err != nil {
		t.Errorf("valid rows: %v", err)
	}
	if err := CheckFlowRows("f.flow.jsonl", []byte(`{"fixture":"f","flow":true,"func":"a","id":"a","implicit":false,"sink":"s","source":"s","type":"string","sink_type":"int"}`+"\n")); err != nil {
		t.Errorf("sink_type: %v", err)
	}
	for name, bad := range map[string]string{
		"sink_type same":    `{"fixture":"f","flow":true,"func":"a","id":"a","implicit":false,"sink":"s","source":"s","type":"int","sink_type":"int"}` + "\n",
		"sink_type unknown": `{"fixture":"f","flow":true,"func":"a","id":"a","implicit":false,"sink":"s","source":"s","type":"int","sink_type":"bool"}` + "\n",
		"missing":           `{"fixture":"f"}` + "\n",
		"unknown":           `{"fixture":"f","flow":true,"func":"a","id":"a","implicit":false,"sink":"s","source":"s","type":"bool"}` + "\n",
		"no id":             `{"fixture":"f","flow":true,"func":"a","implicit":false,"sink":"s","source":"s","type":"int"}` + "\n",
		"not str":           `{"fixture":"f","flow":true,"func":"a","id":"a","implicit":false,"sink":"s","source":"s","type":1}` + "\n",
	} {
		if err := CheckFlowRows("f.flow.jsonl", []byte(bad)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	m := table.Meaning{Flows: []table.Flow{{ID: "a", Type: "string"}}}
	src := "void flow_a() {\n  var x = sourceString();\n  sinkString(x);\n}\nvoid ctrl_1() {\n  final u = sourceString();\n  sinkString('k');\n}\n"
	got, err := FlowLines("f", "fixture.dart", src, m)
	if err != nil || !strings.Contains(string(got), `"id":"a","implicit":false,"sink":"fixture.dart:3:3","source":"fixture.dart:2:11","type":"string"`) ||
		!strings.Contains(string(got), `"id":"ctrl-1","implicit":false,"sink":"fixture.dart:7:3","source":"fixture.dart:6:13","type":"string"`) {
		t.Errorf("a string flow's (and its control's) type is written, at sourceString/sinkString: %s %v", got, err)
	}
	cmp := table.Meaning{Flows: []table.Flow{{ID: "a", Type: "string", SinkType: "int"}}}
	src2 := "void flow_a() {\n  var x = sourceString();\n  sink(x.length);\n}\nvoid ctrl_1() {\n  final u = sourceString();\n  sink(0);\n}\n"
	got, err = FlowLines("f", "fixture.dart", src2, cmp)
	if err != nil || strings.Count(string(got), `"sink_type":"int"`) != 2 || strings.Count(string(got), `"type":"string"`) != 2 {
		t.Errorf("sink_type is written where it differs, on the control too: %s %v", got, err)
	}
	if _, err := FlowLines("f", "fixture.dart", strings.ReplaceAll(src, "String(", "("), m); err == nil {
		t.Error("a string variant that calls source()/sink() instead must fail")
	}
}

// A variant's own declarations are the block above it that mentions its name as a word: ctrl_10's block is not ctrl_1's.
func TestVariantSpanDeclsNameIsAWord(t *testing.T) {
	lines := strings.Split("var ctrl_10 = 1\n\nfunc ctrl_1() {\n}\n", "\n")
	from, to, err := variantSpan(lines, "ctrl_1", true)
	if err != nil || from != 2 || to != 3 {
		t.Errorf("span of ctrl_1 = %d..%d, %v; want the function alone, 2..3", from, to, err)
	}
	lines = strings.Split("var pkg_ctrl_1 = 1\n\nfunc ctrl_1() {\n}\n", "\n")
	if from, _, err := variantSpan(lines, "ctrl_1", true); err != nil || from != 0 {
		t.Errorf("a declaration that has the variant name at its end starts at %d, %v; want 0", from, err)
	}
}
