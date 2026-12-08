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

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:14:6 CtxPkgE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__pkg(a)
	r := c()
	return r
}

func flowCounter_ctrl_1__pkg(n int) func() int {rt.P("carrier/carrier.go:23:6 flowCounter_ctrl_1__pkg")
	return func() int {rt.P("carrier/carrier.go:24:9 func-lit")
		n += 0
		return n
	}
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:30:6 CtxPkgC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__pkg(a)
	r := c()
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
