package main

import (
	"encoding/json"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// origin--name-json: for each type a flow function and two controls, each of which differs from it in one line.

type OInt struct{ A int }

type DInt struct{ p *OInt }

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	h := &DInt{p: &OInt{A: 30}}
	h2 := &DInt{p: &OInt{A: 30}}
	k := h
	s, c := source(), 20
	_, _, _, _ = h2, k, s, c
	body, _ := json.Marshal(&OInt{A: s})
	_ = json.Unmarshal(body, h.p)
	sink(k.p.A)
}

func ctrl_int() {rt.P("fixture.go:26:6 ctrl_int")
	h := &DInt{p: &OInt{A: 30}}
	h2 := &DInt{p: &OInt{A: 30}}
	k := h
	s, c := source(), 20
	_, _, _, _ = h2, k, s, c
	body, _ := json.Marshal(&OInt{A: s})
	_ = json.Unmarshal(body, h.p)
	sink(h2.p.A)
}

func ctrl2_int() {rt.P("fixture.go:37:6 ctrl2_int")
	h := &DInt{p: &OInt{A: 30}}
	h2 := &DInt{p: &OInt{A: 30}}
	k := h
	s, c := source(), 20
	_, _, _, _ = h2, k, s, c
	body, _ := json.Marshal(&OInt{A: c})
	_ = json.Unmarshal(body, h.p)
	sink(k.p.A)
}

type OString struct{ A string }

type DString struct{ p *OString }

func flow_string() {rt.P("fixture.go:52:6 flow_string")
	h := &DString{p: &OString{A: "c30"}}
	h2 := &DString{p: &OString{A: "c30"}}
	k := h
	s, c := sourceString(), "c20"
	_, _, _, _ = h2, k, s, c
	body, _ := json.Marshal(&OString{A: s})
	_ = json.Unmarshal(body, h.p)
	sinkString(k.p.A)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	h := &DString{p: &OString{A: "c30"}}
	h2 := &DString{p: &OString{A: "c30"}}
	k := h
	s, c := sourceString(), "c20"
	_, _, _, _ = h2, k, s, c
	body, _ := json.Marshal(&OString{A: s})
	_ = json.Unmarshal(body, h.p)
	sinkString(h2.p.A)
}

func ctrl2_string() {rt.P("fixture.go:74:6 ctrl2_string")
	h := &DString{p: &OString{A: "c30"}}
	h2 := &DString{p: &OString{A: "c30"}}
	k := h
	s, c := sourceString(), "c20"
	_, _, _, _ = h2, k, s, c
	body, _ := json.Marshal(&OString{A: c})
	_ = json.Unmarshal(body, h.p)
	sinkString(k.p.A)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
