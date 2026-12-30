package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// origin--hold-map: for each type a flow function and two controls, each of which differs from it in one line.

type CInt struct{ m map[string]int }

func mkInt(m map[string]int) *CInt {rt.P("fixture.go:9:6 mkInt")
	return &CInt{m}
}

func flow_int() {rt.P("fixture.go:13:6 flow_int")
	m := map[string]int{"a": 30}
	m2 := map[string]int{"a": 30}
	s, k := source(), 20
	_, _, _ = m2, s, k
	c := mkInt(m)
	c.m["a"] = s
	sink(m["a"])
}

func ctrl_int() {rt.P("fixture.go:23:6 ctrl_int")
	m := map[string]int{"a": 30}
	m2 := map[string]int{"a": 30}
	s, k := source(), 20
	_, _, _ = m2, s, k
	c := mkInt(m)
	c.m["a"] = s
	sink(m2["a"])
}

func ctrl2_int() {rt.P("fixture.go:33:6 ctrl2_int")
	m := map[string]int{"a": 30}
	m2 := map[string]int{"a": 30}
	s, k := source(), 20
	_, _, _ = m2, s, k
	c := mkInt(m)
	c.m["a"] = k
	sink(m["a"])
}

type CString struct{ m map[string]string }

func mkString(m map[string]string) *CString {rt.P("fixture.go:45:6 mkString")
	return &CString{m}
}

func flow_string() {rt.P("fixture.go:49:6 flow_string")
	m := map[string]string{"a": "c30"}
	m2 := map[string]string{"a": "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = m2, s, k
	c := mkString(m)
	c.m["a"] = s
	sinkString(m["a"])
}

func ctrl_string() {rt.P("fixture.go:59:6 ctrl_string")
	m := map[string]string{"a": "c30"}
	m2 := map[string]string{"a": "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = m2, s, k
	c := mkString(m)
	c.m["a"] = s
	sinkString(m2["a"])
}

func ctrl2_string() {rt.P("fixture.go:69:6 ctrl2_string")
	m := map[string]string{"a": "c30"}
	m2 := map[string]string{"a": "c30"}
	s, k := sourceString(), "c20"
	_, _, _ = m2, s, k
	c := mkString(m)
	c.m["a"] = k
	sinkString(m["a"])
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"ctrl2_int": ctrl2_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
	"ctrl2_string": ctrl2_string,
}
