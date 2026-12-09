package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowCounter_flow_returned_capture__xwork(n int) func() int {rt.P("lib/carrier/carrier.go:7:6 flowCounter_flow_returned_capture__xwork")
	return func() int {rt.P("lib/carrier/carrier.go:8:9 func-lit")
		n += 0
		return n
	}
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:14:6 CtxXworkE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__xwork(a)
	r := c()
	sink(r)
}

func flowCounter_flow_returned_capture_string__xwork(n string) func() string {rt.P("lib/carrier/carrier.go:23:6 flowCounter_flow_returned_capture_string__xwork")
	return func() string {rt.P("lib/carrier/carrier.go:24:9 func-lit")
		n += ""
		return n
	}
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:30:6 CtxXworkSE")
	a := ctxSrc
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string__xwork(a)
	r := c()
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
