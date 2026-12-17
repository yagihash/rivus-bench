package main

import (
	"context"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// dyn--scope-impls: for each type a flow function and its control, which differs from it in one line.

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
	s := source()
	ctx := context.WithValue(context.Background(), keyInt{}, handlerInt(logHInt{}))
	ctx.Value(keyInt{}).(handlerInt).Handle(s)
}

func ctrl_int() {rt.P("fixture.go:33:6 ctrl_int")
	s := source()
	ctx := context.WithValue(context.Background(), keyInt{}, handlerInt(dropHInt{}))
	ctx.Value(keyInt{}).(handlerInt).Handle(s)
}

type keyString struct{}

type handlerString interface{ Handle(v string) }

type logHString struct{}

func (logHString) Handle(v string) {rt.P("fixture.go:45:19 logHString.Handle")
	sinkString(v)
}

type dropHString struct{}

func (dropHString) Handle(v string) {rt.P("fixture.go:51:20 dropHString.Handle")
	sinkString("c20")
}

func flow_string() {rt.P("fixture.go:55:6 flow_string")
	s := sourceString()
	ctx := context.WithValue(context.Background(), keyString{}, handlerString(logHString{}))
	ctx.Value(keyString{}).(handlerString).Handle(s)
}

func ctrl_string() {rt.P("fixture.go:61:6 ctrl_string")
	s := sourceString()
	ctx := context.WithValue(context.Background(), keyString{}, handlerString(dropHString{}))
	ctx.Value(keyString{}).(handlerString).Handle(s)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
