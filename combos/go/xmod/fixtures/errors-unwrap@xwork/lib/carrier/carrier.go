package carrier

import (
	"errors"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_unwrap_method__xwork_n struct{ n int }

func (e flow_unwrap_method__xwork_n) Error() string {rt.P("lib/carrier/carrier.go:10:38 flow_unwrap_method__xwork_n.Error")
	return "n"
}

type flow_unwrap_method__xwork_w struct{ inner error }

func (w flow_unwrap_method__xwork_w) Error() string {rt.P("lib/carrier/carrier.go:16:38 flow_unwrap_method__xwork_w.Error")
	return "w"
}

func (w flow_unwrap_method__xwork_w) Unwrap() error {rt.P("lib/carrier/carrier.go:20:38 flow_unwrap_method__xwork_w.Unwrap")
	return w.inner
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:24:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__xwork_n{n: x}
	w := flow_unwrap_method__xwork_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__xwork_n).n
	sink(r)
}

type flow_unwrap_method_string__xwork_n struct{ n string }

func (e flow_unwrap_method_string__xwork_n) Error() string {rt.P("lib/carrier/carrier.go:37:45 flow_unwrap_method_string__xwork_n.Error")
	return "n"
}

type flow_unwrap_method_string__xwork_w struct{ inner error }

func (w flow_unwrap_method_string__xwork_w) Error() string {rt.P("lib/carrier/carrier.go:43:45 flow_unwrap_method_string__xwork_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__xwork_w) Unwrap() error {rt.P("lib/carrier/carrier.go:47:45 flow_unwrap_method_string__xwork_w.Unwrap")
	return w.inner
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:51:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string__xwork_n{n: x}
	w := flow_unwrap_method_string__xwork_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string__xwork_n).n
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
