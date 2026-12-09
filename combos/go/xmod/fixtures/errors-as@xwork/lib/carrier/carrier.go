package carrier

import (
	"errors"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_as_chain__xwork_n struct{ n int }

func (e flow_as_chain__xwork_n) Error() string {rt.P("lib/carrier/carrier.go:10:33 flow_as_chain__xwork_n.Error")
	return "n"
}

type flow_as_chain__xwork_w struct{ inner error }

func (w flow_as_chain__xwork_w) Error() string {rt.P("lib/carrier/carrier.go:16:33 flow_as_chain__xwork_w.Error")
	return "w"
}

func (w flow_as_chain__xwork_w) Unwrap() error {rt.P("lib/carrier/carrier.go:20:33 flow_as_chain__xwork_w.Unwrap")
	return w.inner
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:24:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__xwork_n{n: x}
	w := flow_as_chain__xwork_w{inner: inner}
	var target flow_as_chain__xwork_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

type flow_as_chain_string__xwork_n struct{ n string }

func (e flow_as_chain_string__xwork_n) Error() string {rt.P("lib/carrier/carrier.go:39:40 flow_as_chain_string__xwork_n.Error")
	return "n"
}

type flow_as_chain_string__xwork_w struct{ inner error }

func (w flow_as_chain_string__xwork_w) Error() string {rt.P("lib/carrier/carrier.go:45:40 flow_as_chain_string__xwork_w.Error")
	return "w"
}

func (w flow_as_chain_string__xwork_w) Unwrap() error {rt.P("lib/carrier/carrier.go:49:40 flow_as_chain_string__xwork_w.Unwrap")
	return w.inner
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:53:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string__xwork_n{n: x}
	w := flow_as_chain_string__xwork_w{inner: inner}
	var target flow_as_chain_string__xwork_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
