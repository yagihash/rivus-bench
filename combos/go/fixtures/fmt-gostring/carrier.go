package main

import (
	"fmt"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:8:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__file_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__file_view(s)
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:18:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__file_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__file_view(s)
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:28:6 ctxFileSE")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_gostring_method_string__file_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_string__file_view(s)
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:38:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__file_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_2__file_view(s)
	sinkString(r)
}
