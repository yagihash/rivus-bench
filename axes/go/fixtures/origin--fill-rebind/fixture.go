package main

import (
	"encoding/json"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// origin--fill-rebind: for each type a flow function and two controls, each of which differs from it in one line.

type OInt struct{ A int }

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	o := &OInt{A: 30}
	o2 := &OInt{A: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	body, _ := json.Marshal(&OInt{A: s})
	x := o
	x = &OInt{}
	_ = json.Unmarshal(body, &x)
	sink(x.A)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	o := &OInt{A: 30}
	o2 := &OInt{A: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	body, _ := json.Marshal(&OInt{A: s})
	x := o
	x = &OInt{}
	_ = json.Unmarshal(body, &x)
	sink(o.A)
}

func ctrl2_int() {rt.P("fixture.go:37:6 ctrl2_int")
	o := &OInt{A: 30}
	o2 := &OInt{A: 30}
	s, k := source(), 20
	_, _, _ = o2, s, k
	body, _ := json.Marshal(&OInt{A: k})
	x := o
	x = &OInt{}
	_ = json.Unmarshal(body, &x)
	sink(x.A)
}

type OString struct{ A string }

func flow_string() {rt.P("fixture.go:51:6 flow_string")
	o := &OString{A: "c30"}
	o2 := &OString{A: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	body, _ := json.Marshal(&OString{A: s})
	x := o
	x = &OString{}
	_ = json.Unmarshal(body, &x)
	sinkString(x.A)
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	o := &OString{A: "c30"}
	o2 := &OString{A: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	body, _ := json.Marshal(&OString{A: s})
	x := o
	x = &OString{}
	_ = json.Unmarshal(body, &x)
	sinkString(o.A)
}

func ctrl2_string() {rt.P("fixture.go:75:6 ctrl2_string")
	o := &OString{A: "c30"}
	o2 := &OString{A: "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = o2, s, k
	body, _ := json.Marshal(&OString{A: k})
	x := o
	x = &OString{}
	_ = json.Unmarshal(body, &x)
	sinkString(x.A)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
