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
	want := `{"fixture":"f","flow":false,"func":"ctrl_1","id":"ctrl-1","implicit":false,"sink":"fixture.dart:14:3","source":"fixture.dart:13:13"}
{"fixture":"f","flow":true,"func":"flow_if_cond","id":"if-cond","implicit":true,"sink":"fixture.dart:9:5","source":"fixture.dart:7:13"}
{"fixture":"f","flow":true,"func":"flow_if_then","id":"if-then","implicit":false,"sink":"fixture.dart:4:3","source":"fixture.dart:3:11"}
`
	if string(got) != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if _, err := FlowLines("f", "fixture.dart", strings.Replace(src, "sink(x)", "x", 1), m); err == nil {
		t.Error("a variant without sink() must fail")
	}
}
