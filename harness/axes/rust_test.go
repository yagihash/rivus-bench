package axes

import (
	"strings"
	"testing"
)

// rustBoxTable is a Rust table of the shape the set uses: a helper with its own probe, and a control that reads the other field.
const rustBoxTable = `{"axis":"field","variants":[
 {"name":"local","decls":["struct Box{N} {","    a: {T},","    b: {T},","}"],
  "flow":["let mut o = Box{N} { a: {K}, b: {K2} };","o.a = {SRC};","{SINK}(o.a);"],
  "ctrl":["let mut o = Box{N} { a: {K}, b: {K2} };","o.a = {SRC};","{SINK}(o.b);"]},
 {"name":"call","n_a":"r"},{"name":"nested","n_a":"r"},{"name":"copy-spread","n_a":"r"},{"name":"copy-builtin","n_a":"r"},{"name":"copy-extend","n_a":"r"},{"name":"copy-collect","n_a":"r"},{"name":"copy-loop","n_a":"r"},{"name":"add-ret","n_a":"r"},{"name":"add-inplace","n_a":"r"},{"name":"nest-struct-lit","n_a":"r"},{"name":"nest-struct-set","n_a":"r"},{"name":"nest-struct-for","n_a":"r"},{"name":"nest-list-lit","n_a":"r"},{"name":"nest-list-call","n_a":"r"},{"name":"nest-lists-fld","n_a":"r"},{"name":"nest-lists-top","n_a":"r"},{"name":"mapval-write","n_a":"r"},{"name":"mapval-get","n_a":"r"},{"name":"wrap-option","n_a":"r"},{"name":"wrap-option-call","n_a":"r"},{"name":"wrap-option-unwrap","n_a":"r"},{"name":"wrap-result","n_a":"r"},{"name":"wrap-future","n_a":"r"},{"name":"async-await","n_a":"r"},{"name":"async-later","n_a":"r"},{"name":"async-pat","n_a":"r"},{"name":"async-macro","n_a":"r"},{"name":"box-new-field","n_a":"r"},{"name":"box-new-get","n_a":"r"},{"name":"box-wrap-field","n_a":"r"},{"name":"box-wrap-get","n_a":"r"},{"name":"box-set-field","n_a":"r"},{"name":"box-set-get","n_a":"r"},{"name":"box-plain","n_a":"r"}]}`

func TestGenerateRust(t *testing.T) {
	root := t.TempDir()
	writeTable(t, root, "rust", "field", rustBoxTable)
	files, errs := Generate(root, "rust")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	fx := string(files["axes/rust/fixtures/field--local/fixture.rs"])
	for _, want := range []string{
		"pub(crate) fn flow_int() {\n    let _a = p(\"fixture.rs:", "o.a = source();", "sink_string(o.b);", "    b: String,", `b: "c30".to_string() };`,
	} {
		if !strings.Contains(fx, want) {
			t.Errorf("fixture.rs lacks %q:\n%s", want, fx)
		}
	}
	if !strings.Contains(string(files["axes/rust/fixtures/field--local/main.rs"]), `("ctrl_string", &fixture::ctrl_string)`) {
		t.Error("the driver does not run the controls")
	}
	if c := string(files["axes/rust/fixtures/field--local/Cargo.toml"]); !strings.Contains(c, `name = "field--local"`) || !strings.Contains(c, `edition = "2024"`) {
		t.Errorf("Cargo.toml:\n%s", c)
	}
	again, _ := Generate(root, "rust")
	if string(again["axes/rust/fixtures/field--local/fixture.rs"]) != fx {
		t.Error("a second generation differs")
	}
}

func TestRustEnds(t *testing.T) {
	src := []byte("pub(crate) fn flow_int() {\n    let _a = p(\"fixture.rs:1:15 flow_int\");\n    let a = source();\n    sink(a);\n}\n\npub(crate) fn twice() {\n    sink(1);\n    sink_string(\"\");\n}\n\npub(crate) fn ctrl_string() {\n    let a = source_string();\n    sink_string(a);\n}\n")
	from, to, err := rustEnds(src, "flow_int")
	if err != nil || from != "fixture.rs:3:13" || to != "fixture.rs:4:5" {
		t.Errorf("flow_int: %q %q %v", from, to, err)
	}
	from, to, err = rustEnds(src, "ctrl_string")
	if err != nil || from != "fixture.rs:13:13" || to != "fixture.rs:14:5" {
		t.Errorf("ctrl_string: %q %q %v", from, to, err)
	}
	if _, _, err := rustEnds(src, "twice"); err == nil || !strings.Contains(err.Error(), "2 sink calls") {
		t.Errorf("two sinks: %v", err)
	}
	if _, _, err := rustEnds(src, "nope"); err == nil {
		t.Error("a function that is not there")
	}
}
