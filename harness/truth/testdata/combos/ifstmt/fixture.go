package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
}

func ctxCall(src int) {rt.P("fixture.go:9:6 ctxCall")
	x := 20
	if rt.D() {
		x = src
	}
	sink(x)
}

func flow_then__call() {rt.P("fixture.go:17:6 flow_then__call")
	s := source()
	ctxCall(s)
}

func ctrl_1__call() {rt.P("fixture.go:22:6 ctrl_1__call")
	s := source()
	ctxCtrl(s)
}

func ctxCtrl(src int) {rt.P("fixture.go:27:6 ctxCtrl")
	x := 20
	if rt.D() {
		x = 10
	}
	sink(x)
	_ = src
}

type ctxRunner interface{ Run(src int) }

type ctxImpl struct{}

func (ctxImpl) Run(src int) {rt.P("fixture.go:40:16 ctxImpl.Run")
	x := 20
	if rt.D() {
		x = src
	}
	sink(x)
}

func flow_then__iface() {rt.P("fixture.go:48:6 flow_then__iface")
	s := source()
	var r ctxRunner = ctxImpl{}
	r.Run(s)
}

func flow_then__closure() {rt.P("fixture.go:54:6 flow_then__closure")
	s := source()
	cl := func() {rt.P("fixture.go:56:8 func-lit")
		x := 20
		if rt.D() {
			x = s
		}
		sink(x)
	}
	cl()
}

var flowVariants = map[string]func(){
	"flow_then__call":    flow_then__call,
	"ctrl_1__call":       ctrl_1__call,
	"flow_then__iface":   flow_then__iface,
	"flow_then__closure": flow_then__closure,
}
