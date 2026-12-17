package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// dyn--store-var: for each type a flow function and its control, which differs from it in one line.

type keyInt struct{}

type handlerInt interface{ Handle(v int) }

type logHInt struct{}

func (logHInt) Handle(v int) {rt.P("fixture.go:17:16 logHInt.Handle")
	sink(v)
}

func flow_int() {rt.P("fixture.go:21:6 flow_int")
	var m sync.Map
	m.Store(keyInt{}, handlerInt(logHInt{}))
	s := source()
	_ = s
	x, _ := m.Load(keyInt{})
	h := x.(handlerInt)
	h.Handle(s)
}

func ctrl_int() {rt.P("fixture.go:31:6 ctrl_int")
	var m sync.Map
	m.Store(keyInt{}, handlerInt(logHInt{}))
	s := source()
	_ = s
	x, _ := m.Load(keyInt{})
	h := x.(handlerInt)
	h.Handle(20)
}

type keyString struct{}

type handlerString interface{ Handle(v string) }

type logHString struct{}

func (logHString) Handle(v string) {rt.P("fixture.go:47:19 logHString.Handle")
	sinkString(v)
}

func flow_string() {rt.P("fixture.go:51:6 flow_string")
	var m sync.Map
	m.Store(keyString{}, handlerString(logHString{}))
	s := sourceString()
	_ = s
	x, _ := m.Load(keyString{})
	h := x.(handlerString)
	h.Handle(s)
}

func ctrl_string() {rt.P("fixture.go:61:6 ctrl_string")
	var m sync.Map
	m.Store(keyString{}, handlerString(logHString{}))
	s := sourceString()
	_ = s
	x, _ := m.Load(keyString{})
	h := x.(handlerString)
	h.Handle("c20")
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
