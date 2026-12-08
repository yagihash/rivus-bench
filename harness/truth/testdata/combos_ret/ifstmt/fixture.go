package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
}

func ctxCall(src int) int {rt.P("fixture.go:9:6 ctxCall")
	x := 20
	if rt.D() {
		x = src
	}
	return x
}

func flow_then__call() {rt.P("fixture.go:17:6 flow_then__call")
	s := source()
	sink(ctxCall(s))
}

func ctrl_1__call() {rt.P("fixture.go:22:6 ctrl_1__call")
	s := source()
	sink(ctxCtrl(s))
}

func ctxCtrl(src int) int {rt.P("fixture.go:27:6 ctxCtrl")
	x := 20
	if rt.D() {
		x = 10
	}
	_ = src
	return x
}

var flowVariants = map[string]func(){
	"flow_then__call": flow_then__call,
	"ctrl_1__call":    ctrl_1__call,
}
