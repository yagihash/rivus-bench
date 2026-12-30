package main

import (
	"encoding/json"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// origin--fill-map: for each type a flow function and two controls, each of which differs from it in one line.

type OInt struct{ A int }

func loadInt(body []byte, x map[string]int) {rt.P("fixture.go:13:6 loadInt")
	_ = json.Unmarshal(body, &x)
}

func flow_int() {rt.P("fixture.go:17:6 flow_int")
	m := map[string]int{"A": 30}
	m2 := map[string]int{"A": 30}
	s, k := source(), 20
	_, _, _ = m2, s, k
	body, _ := json.Marshal(&OInt{A: s})
	loadInt(body, m)
	sink(m["A"])
}

func ctrl_int() {rt.P("fixture.go:27:6 ctrl_int")
	m := map[string]int{"A": 30}
	m2 := map[string]int{"A": 30}
	s, k := source(), 20
	_, _, _ = m2, s, k
	body, _ := json.Marshal(&OInt{A: s})
	loadInt(body, m)
	sink(m2["A"])
}

func ctrl2_int() {rt.P("fixture.go:37:6 ctrl2_int")
	m := map[string]int{"A": 30}
	m2 := map[string]int{"A": 30}
	s, k := source(), 20
	_, _, _ = m2, s, k
	body, _ := json.Marshal(&OInt{A: k})
	loadInt(body, m)
	sink(m["A"])
}

type OString struct{ A string }

func loadString(body []byte, x map[string]string) {rt.P("fixture.go:49:6 loadString")
	_ = json.Unmarshal(body, &x)
}

func flow_string() {rt.P("fixture.go:53:6 flow_string")
	m := map[string]string{"A": "c30"}
	m2 := map[string]string{"A": "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = m2, s, k
	body, _ := json.Marshal(&OString{A: s})
	loadString(body, m)
	sinkString(m["A"])
}

func ctrl_string() {rt.P("fixture.go:63:6 ctrl_string")
	m := map[string]string{"A": "c30"}
	m2 := map[string]string{"A": "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = m2, s, k
	body, _ := json.Marshal(&OString{A: s})
	loadString(body, m)
	sinkString(m2["A"])
}

func ctrl2_string() {rt.P("fixture.go:73:6 ctrl2_string")
	m := map[string]string{"A": "c30"}
	m2 := map[string]string{"A": "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = m2, s, k
	body, _ := json.Marshal(&OString{A: k})
	loadString(body, m)
	sinkString(m["A"])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
