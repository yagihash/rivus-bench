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

func flow_string_substring__xwork() {rt.P("app/fixture.go:24:6 flow_string_substring__xwork")
	ctxS := source()
	carrier.CtxXworkE(ctxS)
}

func flow_string_substring_string__xwork() {rt.P("app/fixture.go:29:6 flow_string_substring_string__xwork")
	ctxS := sourceString()
	carrier.CtxXworkSE(ctxS)
}

var flowVariants = map[string]func(){
	"flow_string_substring__xwork": flow_string_substring__xwork,
	"flow_string_substring_string__xwork": flow_string_substring_string__xwork,
}
