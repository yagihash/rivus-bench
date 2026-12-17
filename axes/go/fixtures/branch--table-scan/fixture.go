package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// branch--table-scan: for each type a flow function and its control, which differs from it in one line.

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

func flow_int() {rt.P("fixture.go:22:6 flow_int")
	o := &holdInt{a: 20, b: 20}
	hs := []hdlInt{{"set", setInt}, {"clr", clrInt}}
	for _, h := range hs {
		if h.name == "set" {
			h.fn(o, source())
		}
	}
	sink(o.a)
}

func ctrl_int() {rt.P("fixture.go:33:6 ctrl_int")
	o := &holdInt{a: 20, b: 20}
	hs := []hdlInt{{"set", setInt}, {"clr", clrInt}}
	for _, h := range hs {
		if h.name == "clr" {
			h.fn(o, source())
		}
	}
	sink(o.a)
}

type holdString struct{ a, b string }

type hdlString struct {
	name string
	fn   func(*holdString, string)
}

func setString(o *holdString, v string) {rt.P("fixture.go:51:6 setString")
	o.a = v
}

func clrString(o *holdString, v string) {rt.P("fixture.go:55:6 clrString")
	o.a = "c30"
}

func flow_string() {rt.P("fixture.go:59:6 flow_string")
	o := &holdString{a: "c20", b: "c20"}
	hs := []hdlString{{"set", setString}, {"clr", clrString}}
	for _, h := range hs {
		if h.name == "set" {
			h.fn(o, sourceString())
		}
	}
	sinkString(o.a)
}

func ctrl_string() {rt.P("fixture.go:70:6 ctrl_string")
	o := &holdString{a: "c20", b: "c20"}
	hs := []hdlString{{"set", setString}, {"clr", clrString}}
	for _, h := range hs {
		if h.name == "clr" {
			h.fn(o, sourceString())
		}
	}
	sinkString(o.a)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
