package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// branch--table-find: for each type a flow function and its control, which differs from it in one line.

type holdInt struct{ a, b int }

type hdlInt struct {
	name string
	fn   func(*holdInt, int)
}

func setInt(o *holdInt, v int) {rt.P("fixture.go:14:6 setInt")
	o.a = v
}

func clrInt(o *holdInt, v int) {rt.P("fixture.go:18:6 clrInt")
	o.a = 30
}

func findInt(hs []hdlInt, name string) func(*holdInt, int) {rt.P("fixture.go:22:6 findInt")
	for _, h := range hs {
		if h.name == name {
			return h.fn
		}
	}
	return nil
}

func flow_int() {rt.P("fixture.go:31:6 flow_int")
	o := &holdInt{a: 20, b: 20}
	hs := []hdlInt{{"set", setInt}, {"clr", clrInt}}
	f := findInt(hs, "set")
	f(o, source())
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:39:6 ctrl_int")
	o := &holdInt{a: 20, b: 20}
	hs := []hdlInt{{"set", setInt}, {"clr", clrInt}}
	f := findInt(hs, "clr")
	f(o, source())
	sink(o.a)
}

type holdString struct{ a, b string }

type hdlString struct {
	name string
	fn   func(*holdString, string)
}

func setString(o *holdString, v string) {rt.P("fixture.go:54:6 setString")
	o.a = v
}

func clrString(o *holdString, v string) {rt.P("fixture.go:58:6 clrString")
	o.a = "c30"
}

func findString(hs []hdlString, name string) func(*holdString, string) {rt.P("fixture.go:62:6 findString")
	for _, h := range hs {
		if h.name == name {
			return h.fn
		}
	}
	return nil
}

func flow_string() {rt.P("fixture.go:71:6 flow_string")
	o := &holdString{a: "c20", b: "c20"}
	hs := []hdlString{{"set", setString}, {"clr", clrString}}
	f := findString(hs, "set")
	f(o, sourceString())
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:79:6 ctrl_string")
	o := &holdString{a: "c20", b: "c20"}
	hs := []hdlString{{"set", setString}, {"clr", clrString}}
	f := findString(hs, "clr")
	f(o, sourceString())
	sinkString(o.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
