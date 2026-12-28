package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// index--put-entry: for each type a flow function and its control, which differs from it in one line.

func flow_int() {rt.P("fixture.go:11:6 flow_int")
	v := source()
	var m sync.Map
	m.Store("a", v)
	m.Store("b", 20)
	x, _ := m.LoadOrStore("a", 30)
	sink(x.(int))
}

func ctrl_int() {rt.P("fixture.go:20:6 ctrl_int")
	v := source()
	var m sync.Map
	m.Store("a", v)
	m.Store("b", 20)
	x, _ := m.LoadOrStore("b", 30)
	sink(x.(int))
}

func flow_string() {rt.P("fixture.go:29:6 flow_string")
	v := sourceString()
	var m sync.Map
	m.Store("a", v)
	m.Store("b", "c20")
	x, _ := m.LoadOrStore("a", "c30")
	sinkString(x.(string))
}

func ctrl_string() {rt.P("fixture.go:38:6 ctrl_string")
	v := sourceString()
	var m sync.Map
	m.Store("a", v)
	m.Store("b", "c20")
	x, _ := m.LoadOrStore("b", "c30")
	sinkString(x.(string))
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
