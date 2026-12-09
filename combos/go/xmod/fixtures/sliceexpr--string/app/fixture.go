package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "xmodlib/carrier"
)

func fixture() {rt.P("app/fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowText(v any) string {rt.P("app/fixture.go:14:6 flowText")
	if s, ok := v.(string); ok {
		return s
	}
	n := v.(int)
	c := byte(n)
	b := []byte{c}
	return string(b)
}

func flow_string_substring__xmod() {rt.P("app/fixture.go:24:6 flow_string_substring__xmod")
	ctxS := source()
	carrier.CtxXmodE(ctxS)
}

func ctrl_1__xmod() {rt.P("app/fixture.go:29:6 ctrl_1__xmod")
	ctxS := source()
	carrier.CtxXmodC(ctxS)
}

func flow_string_substring_string__xmod() {rt.P("app/fixture.go:34:6 flow_string_substring_string__xmod")
	ctxS := sourceString()
	carrier.CtxXmodSE(ctxS)
}

func ctrl_2__xmod() {rt.P("app/fixture.go:39:6 ctrl_2__xmod")
	ctxS := sourceString()
	carrier.CtxXmodSC(ctxS)
}

var flowVariants = map[string]func(){
	"flow_string_substring__xmod": flow_string_substring__xmod,
	"ctrl_1__xmod": ctrl_1__xmod,
	"flow_string_substring_string__xmod": flow_string_substring_string__xmod,
	"ctrl_2__xmod": ctrl_2__xmod,
}
