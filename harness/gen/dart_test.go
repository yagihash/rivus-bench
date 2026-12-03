package gen

import (
	"strings"
	"testing"
)

func TestFillProbes(t *testing.T) {
	src := "class T {\n  int m(int a) {\n    {{P}}\n    return a;\n  }\n  bool operator ==(Object o) {\n    {{Q}}\n    return true;\n  }\n}\n"
	src = strings.Replace(src, "{{P}}", probe("T.m"), 1)
	src = strings.Replace(src, "{{Q}}", probe("T.==", "=="), 1)
	out, errs := FillProbes([]byte(src))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	a, b := strings.Split(src, "\n"), strings.Split(string(out), "\n")
	if len(a) != len(b) {
		t.Fatal("line count moved")
	}
	for _, w := range []string{"p('fixture.dart:2:7 T.m');", "p('fixture.dart:6:17 T.==');"} {
		if !strings.Contains(string(out), w) {
			t.Errorf("missing %s in\n%s", w, out)
		}
	}
}

func TestFillProbesErrors(t *testing.T) {
	for name, src := range map[string]string{
		"token missing":    "void f() {\n" + probe("g") + "\n}\n",
		"not a decl":       "void f() =>\n" + probe("f") + "\n",
		"not alone":        "void f() {\n  x(); " + probe("f") + "\n}\n",
		"missing probe":    "void f() {\n  g();\n}\n",
		"missing in class": "class A {\n  int get x {\n    return 1;\n  }\n}\n",
	} {
		if _, errs := FillProbes([]byte(src)); len(errs) == 0 {
			t.Errorf("%s: want an error", name)
		}
	}
	ok := "void f() {\n" + probe("f") + "\n  if (d()) {\n  } else if (d()) {\n  }\n}\n"
	if _, errs := FillProbes([]byte(ok)); len(errs) != 0 {
		t.Errorf("%v", errs)
	}
}

func TestCheckDart(t *testing.T) {
	if errs := CheckDart([]byte("void f() {\n  g(1, 'a(b)'); // h()\n  if (d()) {}\n}\n")); len(errs) != 0 {
		t.Errorf("%v", errs)
	}
	if errs := CheckDart([]byte("void f() {\n  var x = g() + h();\n}\n")); len(errs) != 1 || !strings.Contains(errs[0], ":2:") {
		t.Errorf("%v", errs)
	}
	if errs := CheckDart([]byte(strings.Repeat("if (d()) {}\n", 7))); len(errs) != 1 || !strings.Contains(errs[0], "7 d()") {
		t.Errorf("%v", errs)
	}
}

func TestCountDart(t *testing.T) {
	d, m, _ := CountDart([]byte("t(1);\nif (d()) { t(2); } // d() t(3)\n"))
	if d != 1 || m != 2 {
		t.Errorf("d=%d t=%d", d, m)
	}
}
