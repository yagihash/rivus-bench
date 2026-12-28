package axes

import (
	"strings"
	"testing"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// A Go fixture with two implementations, each with a sink call in its method, as the probes leave it.
const declGo = `package main

type hA struct{}

func (hA) Handle(v int) {rt.P("fixture.go:5:11 hA.Handle")
	sink(v)
}

type hB struct{}

func (hB) Handle(v int) {rt.P("fixture.go:11:11 hB.Handle")
	sink(20)
}

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	hA{}.Handle(source())
}

func ctrl_int() {rt.P("fixture.go:19:6 ctrl_int")
	hB{}.Handle(source())
}
`

func calls(callees ...string) (out []rt.Call) {
	for _, c := range callees {
		out = append(out, rt.Call{File: "fixture.go", Callee: c})
	}
	return out
}

// The sink is the one of the decl'd function that the run entered, and not the other implementation's.
func TestVariantEndsDecls(t *testing.T) {
	tc, v := toolchains["go"], Variant{SinkIn: SinkInDecls}
	src := []byte(declGo)
	from, to, err := variantEnds(tc, v, src, "flow_int", calls("fixture.go:15:6 flow_int", "fixture.go:5:11 hA.Handle"))
	if err != nil || from != "fixture.go:16:14" || to != "fixture.go:6:2" {
		t.Errorf("flow: %q %q %v", from, to, err)
	}
	from, to, err = variantEnds(tc, v, src, "ctrl_int", calls("fixture.go:19:6 ctrl_int", "fixture.go:11:11 hB.Handle"))
	if err != nil || from != "fixture.go:20:14" || to != "fixture.go:12:2" {
		t.Errorf("ctrl: %q %q %v", from, to, err)
	}
	// A variant without sink_in is read as before: the sink call is in the pair function.
	if _, _, err := variantEnds(tc, Variant{}, src, "flow_int", nil); err == nil || !strings.Contains(err.Error(), "0 sink calls") {
		t.Errorf("no sink_in: %v", err)
	}
}

func TestDeclSinkFails(t *testing.T) {
	sinkRE := toolchains["go"].sinkRE
	for _, c := range []struct {
		name, src string
		entered   []rt.Call
		want      string
	}{
		{"no decl'd sink is reached", declGo, calls("fixture.go:15:6 flow_int"), "reached 0 functions"},
		{"both are reached", declGo, calls("fixture.go:5:11 hA.Handle", "fixture.go:11:11 hB.Handle"), "reached 2 functions"},
		{"a decl with two sinks", strings.Replace(declGo, "\tsink(v)\n", "\tsink(v)\n\tsink(v)\n", 1), calls("fixture.go:5:11 hA.Handle"), "2 sink calls"},
		{"a sink in the pair function", strings.Replace(declGo, "\thA{}.Handle(source())\n", "\tsink(source())\n", 1), calls("fixture.go:5:11 hA.Handle"), "in flow_int"},
	} {
		if _, err := declSink([]byte(c.src), "fixture.go", sinkRE, c.entered); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}

// The probes of Dart and Rust are lines of their own.
func TestDeclSinkDartRust(t *testing.T) {
	dart := "class A {\n  void handle(int v) {\n    p('fixture.dart:2:8 A.handle');\n    sink(v);\n  }\n}\n\nvoid flow_int() {\n  p('fixture.dart:8:6 flow_int');\n  A().handle(source());\n}\n"
	got, err := declSink([]byte(dart), "fixture.dart", toolchains["dart"].sinkRE, calls("fixture.dart:2:8 A.handle"))
	if err != nil || got != "fixture.dart:4:5" {
		t.Errorf("dart: %q %v", got, err)
	}
	rs := "impl H for A {\n    fn handle(&self, v: i64) {\n        let _a = p(\"fixture.rs:2:8 handle\");\n        sink(v);\n    }\n}\n"
	got, err = declSink([]byte(rs), "fixture.rs", toolchains["rust"].sinkRE, calls("fixture.rs:2:8 handle"))
	if err != nil || got != "fixture.rs:4:9" {
		t.Errorf("rust: %q %v", got, err)
	}
}

func TestValidateSinkIn(t *testing.T) {
	v := Variant{Name: "x", SinkIn: SinkInDecls, Decls: []string{"func (hA) Handle(v {T}) { {SINK}(v) }"}, Flow: []string{"hA{}.Handle({SRC})"}, Ctrl: []string{"hA{}.Handle({K})"}}
	if errs := validateVariant("go", "dyn", v); len(errs) != 1 || !strings.Contains(errs[0], "has 0 of {SRC}") {
		t.Errorf("a control with no source call: %v", errs)
	}
	v.Ctrl = []string{"hB{}.Handle({SRC})"}
	if errs := validateVariant("go", "dyn", v); len(errs) != 0 {
		t.Errorf("a clean variant: %v", errs)
	}
	for name, mod := range map[string]func(*Variant){
		"a sink in the body": func(v *Variant) { v.Flow = []string{"{SINK}({SRC})"}; v.Ctrl = []string{"{SINK}({K}) // {SRC}"} },
		"no sink in decls":   func(v *Variant) { v.Decls = []string{"type hA struct{}"} },
		"another value":      func(v *Variant) { v.SinkIn = "body" },
	} {
		w := v
		mod(&w)
		if errs := validateVariant("go", "dyn", w); len(errs) == 0 {
			t.Errorf("%s passes", name)
		}
	}
	// Without sink_in a body still has exactly one sink.
	if errs := validateVariant("go", "dyn", Variant{Name: "x", Flow: []string{"f({SRC})"}, Ctrl: []string{"f({K}) // {SRC}"}}); len(errs) == 0 {
		t.Error("a variant with no sink and no sink_in passes")
	}
}
