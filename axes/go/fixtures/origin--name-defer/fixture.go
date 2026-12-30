package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--name-defer: for each type a flow function and two controls, each of which differs from it in one line.

type OInt struct{ a int }

type DInt struct{ p *OInt }

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	h := &DInt{p: &OInt{a: 30}}
	h2 := &DInt{p: &OInt{a: 30}}
	k := h
	s, c := source(), 20
	_, _, _, _ = h2, k, s, c
	defer func() {rt.P("fixture.go:17:8 func-lit")
		sink(k.p.a)
	}()
	h.p.a = s
}

func ctrl_int() {rt.P("fixture.go:23:6 ctrl_int")
	h := &DInt{p: &OInt{a: 30}}
	h2 := &DInt{p: &OInt{a: 30}}
	k := h
	s, c := source(), 20
	_, _, _, _ = h2, k, s, c
	defer func() {rt.P("fixture.go:29:8 func-lit")
		sink(h2.p.a)
	}()
	h.p.a = s
}

func ctrl2_int() {rt.P("fixture.go:35:6 ctrl2_int")
	h := &DInt{p: &OInt{a: 30}}
	h2 := &DInt{p: &OInt{a: 30}}
	k := h
	s, c := source(), 20
	_, _, _, _ = h2, k, s, c
	defer func() {rt.P("fixture.go:41:8 func-lit")
		sink(k.p.a)
	}()
	h.p.a = c
}

type OString struct{ a string }

type DString struct{ p *OString }

func flow_string() {rt.P("fixture.go:51:6 flow_string")
	h := &DString{p: &OString{a: "c30"}}
	h2 := &DString{p: &OString{a: "c30"}}
	k := h
	s, c := sourceString(), "c20"
	_, _, _, _ = h2, k, s, c
	defer func() {rt.P("fixture.go:57:8 func-lit")
		sinkString(k.p.a)
	}()
	h.p.a = s
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	h := &DString{p: &OString{a: "c30"}}
	h2 := &DString{p: &OString{a: "c30"}}
	k := h
	s, c := sourceString(), "c20"
	_, _, _, _ = h2, k, s, c
	defer func() {rt.P("fixture.go:69:8 func-lit")
		sinkString(h2.p.a)
	}()
	h.p.a = s
}

func ctrl2_string() {rt.P("fixture.go:75:6 ctrl2_string")
	h := &DString{p: &OString{a: "c30"}}
	h2 := &DString{p: &OString{a: "c30"}}
	k := h
	s, c := sourceString(), "c20"
	_, _, _, _ = h2, k, s, c
	defer func() {rt.P("fixture.go:81:8 func-lit")
		sinkString(k.p.a)
	}()
	h.p.a = c
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
