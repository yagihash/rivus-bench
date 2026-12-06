package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// v, ok = x forms: a map index, a type assertion and a receive give a second value, and
// the single-value forms of the first two would panic or, for the map, give the zero value.
func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
	m := map[string]int{}
	if rt.D() {
		m["k"] = 5
	}
	v, ok := m["k"]
	rt.T(10 + v)
	if ok {
		rt.T(2)
	}
	var iface interface{} = "s"
	if rt.D() {
		iface = 7
	}
	n, isInt := iface.(int)
	rt.T(10 + n)
	ch := make(chan int, 1)
	if rt.D() {
		ch <- 8
	}
	close(ch)
	r, open := <-ch
	rt.T(10 + r)
	if isInt && open {
		rt.T(3)
	}
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_comma_ok_value() {rt.P("fixture.go:38:6 flow_comma_ok_value")
	m := map[int]int{0: source()}
	k := 20 & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func flow_comma_ok_key() {rt.P("fixture.go:50:6 flow_comma_ok_key")
	m := map[int]int{0: 10}
	k := source() & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func flow_comma_ok_value_string() {rt.P("fixture.go:62:6 flow_comma_ok_value_string")
	m := map[int]string{0: sourceString()}
	k := 20 & 1
	u := "c30"
	_ = u
	v, ok := m[k]
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

func flow_comma_ok_key_string() {rt.P("fixture.go:74:6 flow_comma_ok_key_string")
	m := map[int]string{0: "c10"}
	k := source() & 1
	u := "c30"
	_ = u
	v, ok := m[k]
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

func ctrl_1() {rt.P("fixture.go:86:6 ctrl_1")
	m := map[int]int{0: 10}
	k := 20 & 1
	u := source()
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func ctrl_2() {rt.P("fixture.go:98:6 ctrl_2")
	m := map[int]string{0: "c10"}
	k := 20 & 1
	u := sourceString()
	_ = u
	v, ok := m[k]
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

var flowVariants = map[string]func(){
	"flow_comma_ok_value": flow_comma_ok_value,
	"flow_comma_ok_key": flow_comma_ok_key,
	"flow_comma_ok_value_string": flow_comma_ok_value_string,
	"flow_comma_ok_key_string": flow_comma_ok_key_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
