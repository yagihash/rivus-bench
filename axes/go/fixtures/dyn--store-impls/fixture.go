package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// dyn--store-impls: for each type a flow function and its control, which differs from it in one line.

type keyInt struct{}

type handlerInt interface{ Handle(v int) }

type logHInt struct{}

func (logHInt) Handle(v int) {rt.P("fixture.go:17:16 logHInt.Handle")
	sink(v)
}

type dropHInt struct{}

func (dropHInt) Handle(v int) {rt.P("fixture.go:23:17 dropHInt.Handle")
	sink(20)
}

func flow_int() {rt.P("fixture.go:27:6 flow_int")
	var m sync.Map
	m.Store(keyInt{}, handlerInt(logHInt{}))
	s := source()
	x, _ := m.Load(keyInt{})
	x.(handlerInt).Handle(s)
}

func ctrl_int() {rt.P("fixture.go:35:6 ctrl_int")
	var m sync.Map
	m.Store(keyInt{}, handlerInt(dropHInt{}))
	s := source()
	x, _ := m.Load(keyInt{})
	x.(handlerInt).Handle(s)
}

type keyString struct{}

type handlerString interface{ Handle(v string) }

type logHString struct{}

func (logHString) Handle(v string) {rt.P("fixture.go:49:19 logHString.Handle")
	sinkString(v)
}

type dropHString struct{}

func (dropHString) Handle(v string) {rt.P("fixture.go:55:20 dropHString.Handle")
	sinkString("c20")
}

func flow_string() {rt.P("fixture.go:59:6 flow_string")
	var m sync.Map
	m.Store(keyString{}, handlerString(logHString{}))
	s := sourceString()
	x, _ := m.Load(keyString{})
	x.(handlerString).Handle(s)
}

func ctrl_string() {rt.P("fixture.go:67:6 ctrl_string")
	var m sync.Map
	m.Store(keyString{}, handlerString(dropHString{}))
	s := sourceString()
	x, _ := m.Load(keyString{})
	x.(handlerString).Handle(s)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
