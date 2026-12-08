package main

import (
	"strings"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func ctxFileE(ctxSrc int) {rt.P("carrier.go:8:6 ctxFileE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__file_str(x)
	m := strings.Map(func(r rune) rune {rt.P("carrier.go:13:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__file_out(m)
	sink(r)
}

func ctxFileC(ctxSrc int) {rt.P("carrier.go:20:6 ctxFileC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__file_str(x)
	m := strings.Map(func(r rune) rune {rt.P("carrier.go:25:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__file_out(m)
	sink(r)
}

func ctxFileSE(ctxSrc string) {rt.P("carrier.go:32:6 ctxFileSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flow_map_callback_string__file_str(x)
	m := strings.Map(func(r rune) rune {rt.P("carrier.go:37:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string__file_out(m)
	sinkString(r)
}

func ctxFileSC(ctxSrc string) {rt.P("carrier.go:44:6 ctxFileSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := ctrl_2__file_str(x)
	m := strings.Map(func(r rune) rune {rt.P("carrier.go:49:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_2__file_out(m)
	sinkString(r)
}
