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

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:24:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__pkg_n{n: x}
	w := flow_unwrap_method__pkg_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__pkg_n).n
	return r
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

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:51:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__pkg_n{n: x}
	w := ctrl_1__pkg_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__pkg_n).n
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
