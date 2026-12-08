package main

import (
	"fmt"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) int {rt.P("carrier.go:8:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_string_method__file_s{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_string_method__file_view(s)
	return r
}

func ctxFileC(ctxSrc int) int {rt.P("carrier.go:18:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__file_s{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__file_view(s)
	return r
}
