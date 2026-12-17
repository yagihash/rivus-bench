package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// dyn--store-direct: for each type a flow function and its control, which differs from it in one line.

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
	x.(handlerInt).Handle(s)
}

func ctrl_int() {rt.P("fixture.go:30:6 ctrl_int")
	var m sync.Map
	m.Store(keyInt{}, handlerInt(logHInt{}))
	s := source()
	_ = s
	x, _ := m.Load(keyInt{})
	x.(handlerInt).Handle(20)
}

type keyString struct{}

type handlerString interface{ Handle(v string) }

type logHString struct{}

func (logHString) Handle(v string) {rt.P("fixture.go:45:19 logHString.Handle")
	sinkString(v)
}

func flow_string() {rt.P("fixture.go:49:6 flow_string")
	var m sync.Map
	m.Store(keyString{}, handlerString(logHString{}))
	s := sourceString()
	_ = s
	x, _ := m.Load(keyString{})
	x.(handlerString).Handle(s)
}

func ctrl_string() {rt.P("fixture.go:58:6 ctrl_string")
	var m sync.Map
	m.Store(keyString{}, handlerString(logHString{}))
	s := sourceString()
	_ = s
	x, _ := m.Load(keyString{})
	x.(handlerString).Handle("c20")
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
