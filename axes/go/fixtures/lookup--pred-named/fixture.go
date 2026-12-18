package main

import (
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// lookup--pred-named: for each type a flow function and its control, which differs from it in one line.

type pentInt struct {
	key int
	v   int
}

func differsInt(k, q int) bool {rt.P("fixture.go:16:6 differsInt")
	return k != q
}

func flow_int() {rt.P("fixture.go:20:6 flow_int")
	q := source()
	es := []pentInt{{20, q}, {30, 20}}
	i := slices.IndexFunc(es, func(e pentInt) bool {rt.P("fixture.go:23:28 func-lit")
		return differsInt(e.key, q)
	})
	sink(es[i].v)
}

func ctrl_int() {rt.P("fixture.go:29:6 ctrl_int")
	q := source()
	es := []pentInt{{20, 30}, {30, 20}}
	i := slices.IndexFunc(es, func(e pentInt) bool {rt.P("fixture.go:32:28 func-lit")
		return differsInt(e.key, q)
	})
	sink(es[i].v)
}

type pentString struct {
	key string
	v   string
}

func differsString(k, q string) bool {rt.P("fixture.go:43:6 differsString")
	return k != q
}

func flow_string() {rt.P("fixture.go:47:6 flow_string")
	q := sourceString()
	es := []pentString{{"c20", q}, {"c30", "c20"}}
	i := slices.IndexFunc(es, func(e pentString) bool {rt.P("fixture.go:50:28 func-lit")
		return differsString(e.key, q)
	})
	sinkString(es[i].v)
}

func ctrl_string() {rt.P("fixture.go:56:6 ctrl_string")
	q := sourceString()
	es := []pentString{{"c20", "c30"}, {"c30", "c20"}}
	i := slices.IndexFunc(es, func(e pentString) bool {rt.P("fixture.go:59:28 func-lit")
		return differsString(e.key, q)
	})
	sinkString(es[i].v)
}

var flowVariants = map[string]func(){
	"flow_int": flow_int,
	"ctrl_int": ctrl_int,
	"flow_string": flow_string,
	"ctrl_string": ctrl_string,
}
