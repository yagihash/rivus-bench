package main

import (
	"encoding/json"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// origin--fill-arg: for each type a flow function and two controls, each of which differs from it in one line.

type OInt struct{ A int }

func loadInt(body []byte, x *OInt) {rt.P("fixture.go:13:6 loadInt")
	_ = json.Unmarshal(body, &x)
}

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	o := &OInt{A: 30}
	o2 := &OInt{A: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	body, _ := json.Marshal(&OInt{A: s})
	loadInt(body, o)
	sink(o.A)
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	o := &OInt{A: 30}
	o2 := &OInt{A: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	body, _ := json.Marshal(&OInt{A: s})
	loadInt(body, o)
	sink(o2.A)
}

func ctrl2_int() {rt.P("fixture.go:37:6 ctrl2_int")
	o := &OInt{A: 30}
	o2 := &OInt{A: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	body, _ := json.Marshal(&OInt{A: k})
	loadInt(body, o)
	sink(o.A)
}

type OString struct{ A string }

func loadString(body []byte, x *OString) {rt.P("fixture.go:49:6 loadString")
	_ = json.Unmarshal(body, &x)
}

func flow_string() {rt.P("fixture.go:53:6 flow_string")
	o := &OString{A: "c30"}
	o2 := &OString{A: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	body, _ := json.Marshal(&OString{A: s})
	loadString(body, o)
	sinkString(o.A)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	o := &OString{A: "c30"}
	o2 := &OString{A: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	body, _ := json.Marshal(&OString{A: s})
	loadString(body, o)
	sinkString(o2.A)
}

func ctrl2_string() {rt.P("fixture.go:73:6 ctrl2_string")
	o := &OString{A: "c30"}
	o2 := &OString{A: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	body, _ := json.Marshal(&OString{A: k})
	loadString(body, o)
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
