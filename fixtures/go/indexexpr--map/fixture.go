package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
	m := map[string]int{"a": 1}
	k := "a"
	if rt.D() {
		k = "b"
	}
	// A missing key gives the zero value; the comma-ok form tells it from a stored zero.
	v, ok := m[k]
	rt.T(10 + v)
	if ok {
		rt.T(2)
	} else {
		rt.T(3)
	}
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_map_elem() {rt.P("fixture.go:25:6 flow_map_elem")
	m := map[int]int{0: source(), 1: -5}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := 50
	_ = u
	n[j] = 40
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sink(r)
}

func flow_map_read_key() {rt.P("fixture.go:43:6 flow_map_read_key")
	m := map[int]int{0: 10, 1: -5}
	i := source() & 1
	n := map[int]int{}
	j := 30 & 1
	u := 50
	_ = u
	n[j] = 40
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sink(r)
}

func flow_map_write_key() {rt.P("fixture.go:61:6 flow_map_write_key")
	m := map[int]int{0: 10, 1: -5}
	i := 20 & 1
	n := map[int]int{}
	j := source() & 1
	u := 50
	_ = u
	n[j] = 40
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sink(r)
}

func flow_map_elem_string() {rt.P("fixture.go:79:6 flow_map_elem_string")
	m := map[int]string{0: sourceString(), 1: "mark"}
	i := 20 & 1
	n := map[int]string{}
	j := 30 & 1
	u := "c50"
	_ = u
	n[j] = "c40"
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sinkString(r)
}

func flow_map_read_key_string() {rt.P("fixture.go:97:6 flow_map_read_key_string")
	m := map[int]string{0: "c10", 1: "mark"}
	i := source() & 1
	n := map[int]string{}
	j := 30 & 1
	u := "c50"
	_ = u
	n[j] = "c40"
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sinkString(r)
}

func flow_map_write_key_string() {rt.P("fixture.go:115:6 flow_map_write_key_string")
	m := map[int]string{0: "c10", 1: "mark"}
	i := 20 & 1
	n := map[int]string{}
	j := source() & 1
	u := "c50"
	_ = u
	n[j] = "c40"
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:133:6 ctrl_1")
	m := map[int]int{0: 10, 1: -5}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := source()
	_ = u
	n[j] = 40
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:151:6 ctrl_2")
	m := map[int]string{0: "c10", 1: "mark"}
	i := 20 & 1
	n := map[int]string{}
	j := 30 & 1
	u := sourceString()
	_ = u
	n[j] = "c40"
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_map_elem": flow_map_elem,
	"flow_map_read_key": flow_map_read_key,
	"flow_map_write_key": flow_map_write_key,
	"flow_map_elem_string": flow_map_elem_string,
	"flow_map_read_key_string": flow_map_read_key_string,
	"flow_map_write_key_string": flow_map_write_key_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
