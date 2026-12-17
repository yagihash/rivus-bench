package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// dyn--store-split: for each type a flow function and its control, which differs from it in one line.

type keyInt struct{}

type handlerInt interface{ Handle(v int) }

type logHInt struct{}

func (logHInt) Handle(v int) {rt.P("fixture.go:17:16 logHInt.Handle")
	sink(v)
}

func putInt(m *sync.Map) {rt.P("fixture.go:21:6 putInt")
	m.Store(keyInt{}, handlerInt(logHInt{}))
}

func runInt(m *sync.Map, v int) {rt.P("fixture.go:25:6 runInt")
	x, _ := m.Load(keyInt{})
	x.(handlerInt).Handle(v)
}

func flow_int() {rt.P("fixture.go:30:6 flow_int")
	var m sync.Map
	putInt(&m)
	s := source()
	_ = s
	runInt(&m, s)
}

func ctrl_int() {rt.P("fixture.go:38:6 ctrl_int")
	var m sync.Map
	putInt(&m)
	s := source()
	_ = s
	runInt(&m, 20)
}

type keyString struct{}

type handlerString interface{ Handle(v string) }

type logHString struct{}

func (logHString) Handle(v string) {rt.P("fixture.go:52:19 logHString.Handle")
	sinkString(v)
}

func putString(m *sync.Map) {rt.P("fixture.go:56:6 putString")
	m.Store(keyString{}, handlerString(logHString{}))
}

func runString(m *sync.Map, v string) {rt.P("fixture.go:60:6 runString")
	x, _ := m.Load(keyString{})
	x.(handlerString).Handle(v)
}

func flow_string() {rt.P("fixture.go:65:6 flow_string")
	var m sync.Map
	putString(&m)
	s := sourceString()
	_ = s
	runString(&m, s)
}

func ctrl_string() {rt.P("fixture.go:73:6 ctrl_string")
	var m sync.Map
	putString(&m)
	s := sourceString()
	_ = s
	runString(&m, "c20")
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
