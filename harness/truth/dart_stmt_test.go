package truth

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// takeDart takes the truth of one Dart fixture (fixture.dart) whose row lists kinds.
func takeDart(t *testing.T, fixture, kinds string) (string, error) {
	t.Helper()
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not on PATH")
	}
	root := t.TempDir()
	put := func(name, content string) {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rtSrc, err := os.ReadFile("../rt/dart/lib/rt.dart")
	if err != nil {
		t.Fatal(err)
	}
	put("harness/rt/dart/lib/rt.dart", string(rtSrc))
	put("harness/rt/dart/pubspec.yaml", "name: rivus_bench_rt\nenvironment:\n  sdk: ^3.14.0\n")
	put("grammar/dart/pubspec.yaml", "environment:\n  sdk: ^3.14.0\n")
	put("templates/dart/rows/K.json", `[{"kind":"K","variant":"-","split":"hand","source":"grammar","state":"template","reason":"","template":"x","implicit_calls":[`+kinds+`],"fresh_process":true}]`)
	put("fixtures/dart/k/fixture.dart", ("import 'package:rivus_bench_rt/rt.dart';\n\n" + fixture))
	put("fixtures/dart/k/main.dart", "import 'package:rivus_bench_rt/rt.dart';\nimport 'fixture.dart';\n\nFuture<void> main(List<String> args) => runDriver(args, fixture);\n")
	files, err := Take(root, DartLang)
	return string(files["k.calls.jsonl"]), err
}

// Line numbers below count the import line and the blank line the helper adds.
const lateFixture = `int g() {
  p('fixture.dart:3:5 g');
  return 1;
}

late int top = g();

class T {
  late int fld = g();
}

void fixture() {
  p('fixture.dart:13:6 fixture');
  var a = top;
  var b = T().fld;
  t(a + b);
}
`

func TestDartLateInit(t *testing.T) {
	calls, err := takeDart(t, lateFixture, `"lazy-init"`)
	if err != nil {
		t.Fatal(err)
	}
	// site: the read; stmt: the `late` declaration (not the initializer expression)
	for _, w := range []string{
		`"implicit":true,"kind":"lazy-init","site":"fixture.dart:16:11","stmt":"fixture.dart:8:1"`,
		`"implicit":true,"kind":"lazy-init","site":"fixture.dart:17:15","stmt":"fixture.dart:11:3"`,
	} {
		if !strings.Contains(calls, w) {
			t.Errorf("calls lack %s:\n%s", w, calls)
		}
	}
	// both ways: a lazy-init that the row does not list fails
	if _, err := takeDart(t, lateFixture, ``); err == nil {
		t.Error("an unlisted lazy-init passed")
	}
}

const lazyFixture = `int g() {
  p('fixture.dart:3:5 g');
  return 1;
}

int s = g();

class T {
  static int u = g();
}

void fixture() {
  p('fixture.dart:13:6 fixture');
  t(s + T.u);
}
`

func TestDartLazyNonLate(t *testing.T) {
	calls, err := takeDart(t, lazyFixture, `"lazy-init"`)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{
		`"site":"fixture.dart:16:5","stmt":"fixture.dart:8:1"`,
		`"site":"fixture.dart:16:11","stmt":"fixture.dart:11:3"`,
	} {
		if !strings.Contains(calls, w) {
			t.Errorf("calls lack %s:\n%s", w, calls)
		}
	}
}

func TestDartLateLocalRejected(t *testing.T) {
	src := "int g() {\n  p('fixture.dart:3:5 g');\n  return 1;\n}\n\nvoid fixture() {\n  p('fixture.dart:7:6 fixture');\n  late int x = g();\n  t(x);\n}\n"
	_, err := takeDart(t, src, `"lazy-init"`)
	if err == nil || !strings.Contains(err.Error(), "local late") {
		t.Errorf("a local late read: want a no-position error, got %v", err)
	}
}

const getterFixture = `class T {
  int get v {
    p('fixture.dart:4:11 T.v');
    return 1;
  }

  String toString() {
    p('fixture.dart:9:10 T.toString');
    return 's';
  }
}

void fixture() {
  p('fixture.dart:14:6 fixture');
  var t0 = T();
  var a = t0.v;
  var s = 'a${t0}b';
  t(a + s.length);
}
`

func TestDartGetterAndToString(t *testing.T) {
	calls, err := takeDart(t, getterFixture, `"getter","tostring"`)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{
		`"kind":"getter","site":"fixture.dart:18:14"}`,
		`"kind":"tostring","site":"fixture.dart:19:11","via":"std","via_syntax":"interpolation"}`,
	} {
		if !strings.Contains(calls, w) {
			t.Errorf("calls lack %s:\n%s", w, calls)
		}
	}
	if strings.Contains(calls, `"stmt"`) {
		t.Errorf("getter and tostring have no stmt:\n%s", calls)
	}
	// a listed kind that is not observed fails
	if _, err := takeDart(t, getterFixture, `"getter","tostring","lazy-init"`); err == nil {
		t.Error("an unobserved lazy-init passed")
	}
}
