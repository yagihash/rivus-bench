package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowCounter_flow_returned_capture__pkg(n int) func() int {rt.P("carrier/carrier.go:7:6 flowCounter_flow_returned_capture__pkg")
	return func() int {rt.P("carrier/carrier.go:8:9 func-lit")
		n += 0
		return n
	}
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:14:6 CtxPkgE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__pkg(a)
	r := c()
	sink(r)
}

func flowCounter_ctrl_1__pkg(n int) func() int {rt.P("carrier/carrier.go:23:6 flowCounter_ctrl_1__pkg")
	return func() int {rt.P("carrier/carrier.go:24:9 func-lit")
		n += 0
		return n
	}
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:30:6 CtxPkgC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__pkg(a)
	r := c()
	sink(r)
}

func flowCounter_flow_returned_capture_string__pkg(n string) func() string {rt.P("carrier/carrier.go:39:6 flowCounter_flow_returned_capture_string__pkg")
	return func() string {rt.P("carrier/carrier.go:40:9 func-lit")
		n += ""
		return n
	}
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:46:6 CtxPkgSE")
	a := ctxSrc
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string__pkg(a)
	r := c()
	sinkString(r)
}

func flowCounter_ctrl_2__pkg(n string) func() string {rt.P("carrier/carrier.go:55:6 flowCounter_ctrl_2__pkg")
	return func() string {rt.P("carrier/carrier.go:56:9 func-lit")
		n += ""
		return n
	}
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:62:6 CtxPkgSC")
	a := "c10"
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_2__pkg(a)
	r := c()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
