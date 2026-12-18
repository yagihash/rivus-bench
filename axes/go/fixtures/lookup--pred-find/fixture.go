package main

import (
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// lookup--pred-find: for each type a flow function and its control, which differs from it in one line.

type pentInt struct {
	key int
	v   int
}

func flow_int() {rt.P("fixture.go:16:6 flow_int")
	q := source()
	es := []pentInt{{20, q}, {30, 20}}
	i := slices.IndexFunc(es, func(e pentInt) bool {rt.P("fixture.go:19:28 func-lit")
		return e.key != q
	})
	sink(es[i].v)
}

func ctrl_int() {rt.P("fixture.go:25:6 ctrl_int")
	q := source()
	es := []pentInt{{20, 30}, {30, 20}}
	i := slices.IndexFunc(es, func(e pentInt) bool {rt.P("fixture.go:28:28 func-lit")
		return e.key != q
	})
	sink(es[i].v)
}

type pentString struct {
	key string
	v   string
}

func flow_string() {rt.P("fixture.go:39:6 flow_string")
	q := sourceString()
	es := []pentString{{"c20", q}, {"c30", "c20"}}
	i := slices.IndexFunc(es, func(e pentString) bool {rt.P("fixture.go:42:28 func-lit")
		return e.key != q
	})
	sinkString(es[i].v)
}

func ctrl_string() {rt.P("fixture.go:48:6 ctrl_string")
	q := sourceString()
	es := []pentString{{"c20", "c30"}, {"c30", "c20"}}
	i := slices.IndexFunc(es, func(e pentString) bool {rt.P("fixture.go:51:28 func-lit")
		return e.key != q
	})
	sinkString(es[i].v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
