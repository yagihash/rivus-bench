package carrier

import (
	"errors"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_unwrap_method__xmod_n struct{ n int }

func (e flow_unwrap_method__xmod_n) Error() string {rt.P("lib/carrier/carrier.go:10:37 flow_unwrap_method__xmod_n.Error")
	return "n"
}

type flow_unwrap_method__xmod_w struct{ inner error }

func (w flow_unwrap_method__xmod_w) Error() string {rt.P("lib/carrier/carrier.go:16:37 flow_unwrap_method__xmod_w.Error")
	return "w"
}

func (w flow_unwrap_method__xmod_w) Unwrap() error {rt.P("lib/carrier/carrier.go:20:37 flow_unwrap_method__xmod_w.Unwrap")
	return w.inner
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:24:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__xmod_n{n: x}
	w := flow_unwrap_method__xmod_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__xmod_n).n
	sink(r)
}

type ctrl_1__xmod_n struct{ n int }

func (e ctrl_1__xmod_n) Error() string {rt.P("lib/carrier/carrier.go:37:25 ctrl_1__xmod_n.Error")
	return "n"
}

type ctrl_1__xmod_w struct{ inner error }

func (w ctrl_1__xmod_w) Error() string {rt.P("lib/carrier/carrier.go:43:25 ctrl_1__xmod_w.Error")
	return "w"
}

func (w ctrl_1__xmod_w) Unwrap() error {rt.P("lib/carrier/carrier.go:47:25 ctrl_1__xmod_w.Unwrap")
	return w.inner
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:51:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__xmod_n{n: x}
	w := ctrl_1__xmod_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__xmod_n).n
	sink(r)
}

type flow_unwrap_method_string__xmod_n struct{ n string }

func (e flow_unwrap_method_string__xmod_n) Error() string {rt.P("lib/carrier/carrier.go:64:44 flow_unwrap_method_string__xmod_n.Error")
	return "n"
}

type flow_unwrap_method_string__xmod_w struct{ inner error }

func (w flow_unwrap_method_string__xmod_w) Error() string {rt.P("lib/carrier/carrier.go:70:44 flow_unwrap_method_string__xmod_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__xmod_w) Unwrap() error {rt.P("lib/carrier/carrier.go:74:44 flow_unwrap_method_string__xmod_w.Unwrap")
	return w.inner
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:78:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string__xmod_n{n: x}
	w := flow_unwrap_method_string__xmod_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string__xmod_n).n
	sinkString(r)
}

type ctrl_2__xmod_n struct{ n string }

func (e ctrl_2__xmod_n) Error() string {rt.P("lib/carrier/carrier.go:91:25 ctrl_2__xmod_n.Error")
	return "n"
}

type ctrl_2__xmod_w struct{ inner error }

func (w ctrl_2__xmod_w) Error() string {rt.P("lib/carrier/carrier.go:97:25 ctrl_2__xmod_w.Error")
	return "w"
}

func (w ctrl_2__xmod_w) Unwrap() error {rt.P("lib/carrier/carrier.go:101:25 ctrl_2__xmod_w.Unwrap")
	return w.inner
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:105:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__xmod_n{n: x}
	w := ctrl_2__xmod_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_2__xmod_n).n
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
