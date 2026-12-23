package axes

import (
	"strings"
	"testing"
)

// boxTable is a Dart table of the shape the set uses: a helper with its own probe, and a control that reads the other field.
const boxTable = `{"axis":"field","variants":[
 {"name":"local","decls":["class Box{N} {","  {T} a = {K};","  {T} b = {K2};","}"],
  "flow":["final o = Box{N}();","o.a = {SRC};","{SINK}(o.a);"],
  "ctrl":["final o = Box{N}();","o.a = {SRC};","{SINK}(o.b);"]},
 {"name":"call","n_a":"r"},{"name":"nested","n_a":"r"},{"name":"copy-spread","n_a":"r"},{"name":"copy-builtin","n_a":"r"},{"name":"copy-extend","n_a":"r"},{"name":"copy-collect","n_a":"r"},{"name":"copy-loop","n_a":"r"},{"name":"add-ret","n_a":"r"},{"name":"add-inplace","n_a":"r"},{"name":"nest-struct-lit","n_a":"r"},{"name":"nest-struct-set","n_a":"r"},{"name":"nest-struct-for","n_a":"r"},{"name":"nest-list-lit","n_a":"r"},{"name":"nest-list-call","n_a":"r"},{"name":"nest-lists-fld","n_a":"r"},{"name":"nest-lists-top","n_a":"r"},{"name":"mapval-write","n_a":"r"},{"name":"mapval-get","n_a":"r"},{"name":"wrap-option","n_a":"r"},{"name":"wrap-option-call","n_a":"r"},{"name":"wrap-option-unwrap","n_a":"r"},{"name":"wrap-result","n_a":"r"},{"name":"wrap-future","n_a":"r"},{"name":"async-await","n_a":"r"},{"name":"async-later","n_a":"r"},{"name":"async-pat","n_a":"r"},{"name":"async-macro","n_a":"r"},{"name":"box-new-field","n_a":"r"},{"name":"box-new-get","n_a":"r"},{"name":"box-wrap-field","n_a":"r"},{"name":"box-wrap-get","n_a":"r"},{"name":"box-set-field","n_a":"r"},{"name":"box-set-get","n_a":"r"},{"name":"box-plain","n_a":"r"}]}`

func TestGenerateDart(t *testing.T) {
	root := t.TempDir()
	writeTable(t, root, "dart", "field", boxTable)
	files, errs := Generate(root, "dart")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	fx := string(files["axes/dart/fixtures/field--local/fixture.dart"])
	for _, want := range []string{
		"void flow_int() {\n  p('fixture.dart:", "o.a = source();", "sinkString(o.b);", "String b = 'c30';", "'ctrl_string': ctrl_string};",
	} {
		if !strings.Contains(fx, want) {
			t.Errorf("fixture.dart lacks %q:\n%s", want, fx)
		}
	}
	if !strings.Contains(string(files["axes/dart/fixtures/field--local/main.dart"]), "runDriver(args, () {}, flows: flowVariants)") {
		t.Error("no driver")
	}
	again, _ := Generate(root, "dart")
	if string(again["axes/dart/fixtures/field--local/fixture.dart"]) != fx {
		t.Error("a second generation differs")
	}
}

func TestDartEnds(t *testing.T) {
	src := []byte("void flow_int() {\n  p('fixture.dart:1:6 flow_int');\n  final a = source();\n  sink(a);\n}\n\nvoid twice() {\n  sink(1);\n  sinkString('');\n}\n\nvoid ctrl_string() {\n  final a = sourceString();\n  sinkString(a);\n}\n")
	from, to, err := dartEnds(src, "flow_int")
	if err != nil || from != "fixture.dart:3:13" || to != "fixture.dart:4:3" {
		t.Errorf("flow_int: %q %q %v", from, to, err)
	}
	from, to, err = dartEnds(src, "ctrl_string")
	if err != nil || from != "fixture.dart:13:13" || to != "fixture.dart:14:3" {
		t.Errorf("ctrl_string: %q %q %v", from, to, err)
	}
	if _, _, err := dartEnds(src, "twice"); err == nil || !strings.Contains(err.Error(), "2 sink calls") {
		t.Errorf("two sinks: %v", err)
	}
	if _, _, err := dartEnds(src, "nope"); err == nil {
		t.Error("a function that is not there")
	}
}

// A body that awaits is an async function, and dartEnds finds its header.
func TestDartAsyncFlow(t *testing.T) {
	src, err := renderDart("field--wrap-future", []pairBody{{flowFn: "flow_int", ctrlFn: "ctrl_int",
		flow: []string{"final e = await Future.value(source());", "sink(e);"}, ctrl: []string{"final e = await Future.value(source());", "sink(1);"}}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "Future<void> flow_int() async {\n") || !strings.Contains(string(src), "Future<void> ctrl_int() async {\n") {
		t.Fatalf("no async header:\n%s", src)
	}
	from, to, err := dartEnds(src, "flow_int")
	if err != nil || !strings.HasPrefix(from, "fixture.dart:") || !strings.HasPrefix(to, "fixture.dart:") {
		t.Errorf("flow_int: %q %q %v", from, to, err)
	}
}
