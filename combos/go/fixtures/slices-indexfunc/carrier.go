package main

import (
	"slices"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileI(ctxSrc int) {rt.P("carrier.go:8:6 ctxFileI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__file_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("carrier.go:13:27 func-lit")
		return flow_indexfunc_predicate__file_neg(v)
	})
	sink(i)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:19:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__file_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("carrier.go:24:27 func-lit")
		return ctrl_1__file_neg(v)
	})
	sink(i)
}

func ctxFileSI(ctxSrc string) {rt.P("carrier.go:30:6 ctxFileSI")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_indexfunc_predicate_string__file_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("carrier.go:35:27 func-lit")
		return flow_indexfunc_predicate_string__file_neg(v)
	})
	sink(i)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:41:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__file_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("carrier.go:46:27 func-lit")
		return ctrl_2__file_neg(v)
	})
	sink(i)
}
