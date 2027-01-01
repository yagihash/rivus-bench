package main

import (
	"encoding/json"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// origin--fill-field: for each type a flow function and two controls, each of which differs from it in one line.

type OInt struct{ A int }

type HInt struct{ P *OInt }

func flow_int() {rt.P("fixture.go:15:6 flow_int")
	o := &OInt{A: 30}
	o2 := &OInt{A: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	body, _ := json.Marshal(HInt{&OInt{A: s}})
	g := HInt{o}
	_ = json.Unmarshal(body, &g)
	sink(o.A)
}

func ctrl_int() {rt.P("fixture.go:26:6 ctrl_int")
	o := &OInt{A: 30}
	o2 := &OInt{A: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	body, _ := json.Marshal(HInt{&OInt{A: s}})
	g := HInt{o}
	_ = json.Unmarshal(body, &g)
	sink(o2.A)
}

func ctrl2_int() {rt.P("fixture.go:37:6 ctrl2_int")
	o := &OInt{A: 30}
	o2 := &OInt{A: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	body, _ := json.Marshal(HInt{&OInt{A: k}})
	g := HInt{o}
	_ = json.Unmarshal(body, &g)
	sink(o.A)
}

type OString struct{ A string }

type HString struct{ P *OString }

func flow_string() {rt.P("fixture.go:52:6 flow_string")
	o := &OString{A: "c30"}
	o2 := &OString{A: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	body, _ := json.Marshal(HString{&OString{A: s}})
	g := HString{o}
	_ = json.Unmarshal(body, &g)
	sinkString(o.A)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	o := &OString{A: "c30"}
	o2 := &OString{A: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	body, _ := json.Marshal(HString{&OString{A: s}})
	g := HString{o}
	_ = json.Unmarshal(body, &g)
	sinkString(o2.A)
}

func ctrl2_string() {rt.P("fixture.go:74:6 ctrl2_string")
	o := &OString{A: "c30"}
	o2 := &OString{A: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	body, _ := json.Marshal(HString{&OString{A: k}})
	g := HString{o}
	_ = json.Unmarshal(body, &g)
	sinkString(o.A)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
