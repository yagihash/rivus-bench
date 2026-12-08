package carrier

import (
	"errors"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_unwrap_method__pkg_n struct{ n int }

func (e flow_unwrap_method__pkg_n) Error() string {rt.P("carrier/carrier.go:10:36 flow_unwrap_method__pkg_n.Error")
	return "n"
}

type flow_unwrap_method__pkg_w struct{ inner error }

func (w flow_unwrap_method__pkg_w) Error() string {rt.P("carrier/carrier.go:16:36 flow_unwrap_method__pkg_w.Error")
	return "w"
}

func (w flow_unwrap_method__pkg_w) Unwrap() error {rt.P("carrier/carrier.go:20:36 flow_unwrap_method__pkg_w.Unwrap")
	return w.inner
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:24:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__pkg_n{n: x}
	w := flow_unwrap_method__pkg_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__pkg_n).n
	sink(r)
}

type ctrl_1__pkg_n struct{ n int }

func (e ctrl_1__pkg_n) Error() string {rt.P("carrier/carrier.go:37:24 ctrl_1__pkg_n.Error")
	return "n"
}

type ctrl_1__pkg_w struct{ inner error }

func (w ctrl_1__pkg_w) Error() string {rt.P("carrier/carrier.go:43:24 ctrl_1__pkg_w.Error")
	return "w"
}

func (w ctrl_1__pkg_w) Unwrap() error {rt.P("carrier/carrier.go:47:24 ctrl_1__pkg_w.Unwrap")
	return w.inner
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:51:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__pkg_n{n: x}
	w := ctrl_1__pkg_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__pkg_n).n
	sink(r)
}

type flow_unwrap_method_string__pkg_n struct{ n string }

func (e flow_unwrap_method_string__pkg_n) Error() string {rt.P("carrier/carrier.go:64:43 flow_unwrap_method_string__pkg_n.Error")
	return "n"
}

type flow_unwrap_method_string__pkg_w struct{ inner error }

func (w flow_unwrap_method_string__pkg_w) Error() string {rt.P("carrier/carrier.go:70:43 flow_unwrap_method_string__pkg_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__pkg_w) Unwrap() error {rt.P("carrier/carrier.go:74:43 flow_unwrap_method_string__pkg_w.Unwrap")
	return w.inner
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:78:6 CtxPkgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string__pkg_n{n: x}
	w := flow_unwrap_method_string__pkg_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string__pkg_n).n
	sinkString(r)
}

type ctrl_2__pkg_n struct{ n string }

func (e ctrl_2__pkg_n) Error() string {rt.P("carrier/carrier.go:91:24 ctrl_2__pkg_n.Error")
	return "n"
}

type ctrl_2__pkg_w struct{ inner error }

func (w ctrl_2__pkg_w) Error() string {rt.P("carrier/carrier.go:97:24 ctrl_2__pkg_w.Error")
	return "w"
}

func (w ctrl_2__pkg_w) Unwrap() error {rt.P("carrier/carrier.go:101:24 ctrl_2__pkg_w.Unwrap")
	return w.inner
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:105:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__pkg_n{n: x}
	w := ctrl_2__pkg_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_2__pkg_n).n
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
