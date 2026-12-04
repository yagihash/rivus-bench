package wrap

import (
	"strings"
	"testing"
)

const dartPlain = `void f() {
  p('fixture.dart:1:6 f');
  t(1);
}
int g(int x) => x + h(1); // @p 16-24 fixture.dart:4:5 g
void k() {
  p('fixture.dart:5:6 k');
  [1].forEach((v) {
    p('fixture.dart:6:16 func-lit');
    t(v);
  }); f();
}
`

func TestDart(t *testing.T) {
	out, m, err := Dart([]byte(dartPlain))
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, w := range []string{
		"  final $a = p('fixture.dart:1:6 f'); try {\n",
		"int g(int x) => px(p('fixture.dart:4:5 g'), () => x + h(1)); // @p 16-24",
		"  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }); f();\n",
	} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in\n%s", w, got)
		}
	}
	if strings.Count(got, "\n") != strings.Count(dartPlain, "\n") {
		t.Error("the line count moved")
	}
	// every call of the wrapped copy points back at its own token of the committed source
	plain, wrapped := strings.Split(dartPlain, "\n"), strings.Split(got, "\n")
	for _, c := range []struct{ line, tok string }{{"5", "h(1)"}, {"11", "f()"}} {
		n := map[string]int{"5": 5, "11": 11}[c.line]
		w := strings.Index(wrapped[n-1], c.tok) + 1
		col, err := m.Back(n, w)
		if err != nil || strings.Index(plain[n-1], c.tok)+1 != col {
			t.Errorf("%s: column %d in the wrapped copy maps to %d (%v), want %d", c.tok, w, col, err, strings.Index(plain[n-1], c.tok)+1)
		}
	}
}

func TestDartErrors(t *testing.T) {
	for name, src := range map[string]string{
		"the closing brace does not start its line": "void f() {\n  p('x');\n  t(1); }\n",
		"a bad marker": "int g() => 1; // @p 5-99 fixture.dart:1:5 g\n",
	} {
		if _, _, err := Dart([]byte(src)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
