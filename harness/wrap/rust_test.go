package wrap

import (
	"strings"
	"testing"
)

const rustPlain = `fn f() {
    let _a = p("fixture.rs:1:4 f");
    g(1);
}
`

func TestRust(t *testing.T) {
	out, m, err := Rust([]byte(rustPlain))
	if err != nil {
		t.Fatal(err)
	}
	if want := "    let _a = p(\"fixture.rs:1:4 f\").guard();\n"; !strings.Contains(string(out), want) {
		t.Errorf("missing %q in\n%s", want, out)
	}
	if strings.Count(string(out), "\n") != strings.Count(rustPlain, "\n") {
		t.Error("the line count moved")
	}
	if col, err := m.Back(3, 5); err != nil || col != 5 {
		t.Errorf("a call on another line moved: %d %v", col, err)
	}
}

func TestRustErrors(t *testing.T) {
	for name, src := range map[string]string{
		"the probe shares its line":  "fn f() { let _a = p(\"x\"); }\n",
		"the probe has no semicolon": "fn f() {\n    let _a = p(\"x\")\n}\n",
	} {
		if _, _, err := Rust([]byte(src)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
