package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "xmodlib/carrier"
)

func fixture() {rt.P("app/fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowAsStringint(v int) string {rt.P("app/fixture.go:14:6 flowAsStringint")
	b := byte(v & 127)
	return string([]byte{b})
}

func flowAsStringstring(v string) string {rt.P("app/fixture.go:19:6 flowAsStringstring")
	return v
}

func flowAddRuneint(r int, ch rune) int {rt.P("app/fixture.go:23:6 flowAddRuneint")
	return int(ch)
}

func flowAddRunestring(r string, ch rune) string {rt.P("app/fixture.go:27:6 flowAddRunestring")
	return r + string(ch)
}

func flow_string_rune__xmod() {rt.P("app/fixture.go:31:6 flow_string_rune__xmod")
	ctxS := source()
	carrier.CtxXmodE(ctxS)
}

func ctrl_1__xmod() {rt.P("app/fixture.go:36:6 ctrl_1__xmod")
	ctxS := source()
	carrier.CtxXmodC(ctxS)
}

func flow_string_rune_string__xmod() {rt.P("app/fixture.go:41:6 flow_string_rune_string__xmod")
	ctxS := sourceString()
	carrier.CtxXmodSE(ctxS)
}

func ctrl_2__xmod() {rt.P("app/fixture.go:46:6 ctrl_2__xmod")
	ctxS := sourceString()
	carrier.CtxXmodSC(ctxS)
}

var flowVariants = map[string]func(){
	"flow_string_rune__xmod": flow_string_rune__xmod,
	"ctrl_1__xmod": ctrl_1__xmod,
	"flow_string_rune_string__xmod": flow_string_rune_string__xmod,
	"ctrl_2__xmod": ctrl_2__xmod,
}
