package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "xmodlib/carrier"
)

func fixture() {rt.P("app/fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowBox[T any] struct {
	v T
	w T
}

func flow_generic_field__xwork() {rt.P("app/fixture.go:19:6 flow_generic_field__xwork")
	ctxS := source()
	carrier.CtxXworkE(ctxS)
}

func flow_generic_field_string__xwork() {rt.P("app/fixture.go:24:6 flow_generic_field_string__xwork")
	ctxS := sourceString()
	carrier.CtxXworkSE(ctxS)
}

var flowVariants = map[string]func(){
	"flow_generic_field__xwork": flow_generic_field__xwork,
	"flow_generic_field_string__xwork": flow_generic_field_string__xwork,
}
