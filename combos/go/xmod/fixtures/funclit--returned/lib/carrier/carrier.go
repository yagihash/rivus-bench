package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowCounter_flow_returned_capture__xmod(n int) func() int {rt.P("lib/carrier/carrier.go:7:6 flowCounter_flow_returned_capture__xmod")
	return func() int {rt.P("lib/carrier/carrier.go:8:9 func-lit")
		n += 0
		return n
	}
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:14:6 CtxXmodE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__xmod(a)
	r := c()
	sink(r)
}

func flowCounter_ctrl_1__xmod(n int) func() int {rt.P("lib/carrier/carrier.go:23:6 flowCounter_ctrl_1__xmod")
	return func() int {rt.P("lib/carrier/carrier.go:24:9 func-lit")
		n += 0
		return n
	}
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:30:6 CtxXmodC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__xmod(a)
	r := c()
	sink(r)
}

func flowCounter_flow_returned_capture_string__xmod(n string) func() string {rt.P("lib/carrier/carrier.go:39:6 flowCounter_flow_returned_capture_string__xmod")
	return func() string {rt.P("lib/carrier/carrier.go:40:9 func-lit")
		n += ""
		return n
	}
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:46:6 CtxXmodSE")
	a := ctxSrc
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string__xmod(a)
	r := c()
	sinkString(r)
}

func flowCounter_ctrl_2__xmod(n string) func() string {rt.P("lib/carrier/carrier.go:55:6 flowCounter_ctrl_2__xmod")
	return func() string {rt.P("lib/carrier/carrier.go:56:9 func-lit")
		n += ""
		return n
	}
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:62:6 CtxXmodSC")
	a := "c10"
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_2__xmod(a)
	r := c()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
