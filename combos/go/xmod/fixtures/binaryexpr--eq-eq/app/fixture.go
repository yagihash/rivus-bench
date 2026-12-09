package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "xmodlib/carrier"
)

func fixture() {rt.P("app/fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowKeyint(v int) int {rt.P("app/fixture.go:14:6 flowKeyint")
	return v & 1
}

func flowKeystring(v string) string {rt.P("app/fixture.go:18:6 flowKeystring")
	n := len(v) - 1
	return v[n:]
}

func flow_left__xmod() {rt.P("app/fixture.go:23:6 flow_left__xmod")
	ctxS := source()
	carrier.CtxXmodI(ctxS)
}

func ctrl_1__xmod() {rt.P("app/fixture.go:28:6 ctrl_1__xmod")
	ctxS := source()
	carrier.CtxXmodC(ctxS)
}

func flow_left_string__xmod() {rt.P("app/fixture.go:33:6 flow_left_string__xmod")
	ctxS := sourceString()
	carrier.CtxXmodSI(ctxS)
}

func ctrl_2__xmod() {rt.P("app/fixture.go:38:6 ctrl_2__xmod")
	ctxS := sourceString()
	carrier.CtxXmodSC(ctxS)
}

var flowVariants = map[string]func(){
	"flow_left__xmod": flow_left__xmod,
	"ctrl_1__xmod": ctrl_1__xmod,
	"flow_left_string__xmod": flow_left_string__xmod,
	"ctrl_2__xmod": ctrl_2__xmod,
}
