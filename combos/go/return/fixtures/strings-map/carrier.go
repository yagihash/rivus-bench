package main

import (
	"strings"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:8:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__file_str(x)
	m := strings.Map(func(r rune) rune {rt.P("carrier.go:13:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__file_out(m)
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:20:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__file_str(x)
	m := strings.Map(func(r rune) rune {rt.P("carrier.go:25:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__file_out(m)
	return r
}
