package main

import (
	"context"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// dyn--scope-var: for each type a flow function and its control, which differs from it in one line.

type keyInt struct{}

type handlerInt interface{ Handle(v int) }

type logHInt struct{}

func (logHInt) Handle(v int) {rt.P("fixture.go:17:16 logHInt.Handle")
	sink(v)
}

func flow_int() {rt.P("fixture.go:21:6 flow_int")
	ctx := context.WithValue(context.Background(), keyInt{}, handlerInt(logHInt{}))
	s := source()
	_ = s
	h := ctx.Value(keyInt{}).(handlerInt)
	h.Handle(s)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	ctx := context.WithValue(context.Background(), keyInt{}, handlerInt(logHInt{}))
	s := source()
	_ = s
	h := ctx.Value(keyInt{}).(handlerInt)
	h.Handle(20)
}

type keyString struct{}

type handlerString interface{ Handle(v string) }

type logHString struct{}

func (logHString) Handle(v string) {rt.P("fixture.go:43:19 logHString.Handle")
	sinkString(v)
}

func flow_string() {rt.P("fixture.go:47:6 flow_string")
	ctx := context.WithValue(context.Background(), keyString{}, handlerString(logHString{}))
	s := sourceString()
	_ = s
	h := ctx.Value(keyString{}).(handlerString)
	h.Handle(s)
}

func ctrl_string() {rt.P("fixture.go:55:6 ctrl_string")
	ctx := context.WithValue(context.Background(), keyString{}, handlerString(logHString{}))
	s := sourceString()
	_ = s
	h := ctx.Value(keyString{}).(handlerString)
	h.Handle("c20")
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
