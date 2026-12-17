package main

import (
	"context"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// dyn--scope-split: for each type a flow function and its control, which differs from it in one line.

type keyInt struct{}

type handlerInt interface{ Handle(v int) }

type logHInt struct{}

func (logHInt) Handle(v int) {rt.P("fixture.go:17:16 logHInt.Handle")
	sink(v)
}

func mwInt(ctx context.Context) context.Context {rt.P("fixture.go:21:6 mwInt")
	return context.WithValue(ctx, keyInt{}, handlerInt(logHInt{}))
}

func serveInt(ctx context.Context, v int) {rt.P("fixture.go:25:6 serveInt")
	ctx.Value(keyInt{}).(handlerInt).Handle(v)
}

func flow_int() {rt.P("fixture.go:29:6 flow_int")
	ctx := mwInt(context.Background())
	s := source()
	_ = s
	serveInt(ctx, s)
}

func ctrl_int() {rt.P("fixture.go:36:6 ctrl_int")
	ctx := mwInt(context.Background())
	s := source()
	_ = s
	serveInt(ctx, 20)
}

type keyString struct{}

type handlerString interface{ Handle(v string) }

type logHString struct{}

func (logHString) Handle(v string) {rt.P("fixture.go:49:19 logHString.Handle")
	sinkString(v)
}

func mwString(ctx context.Context) context.Context {rt.P("fixture.go:53:6 mwString")
	return context.WithValue(ctx, keyString{}, handlerString(logHString{}))
}

func serveString(ctx context.Context, v string) {rt.P("fixture.go:57:6 serveString")
	ctx.Value(keyString{}).(handlerString).Handle(v)
}

func flow_string() {rt.P("fixture.go:61:6 flow_string")
	ctx := mwString(context.Background())
	s := sourceString()
	_ = s
	serveString(ctx, s)
}

func ctrl_string() {rt.P("fixture.go:68:6 ctrl_string")
	ctx := mwString(context.Background())
	s := sourceString()
	_ = s
	serveString(ctx, "c20")
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
