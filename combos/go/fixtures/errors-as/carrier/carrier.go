package carrier

import (
	"errors"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_as_chain__pkg_n struct{ n int }

func (e flow_as_chain__pkg_n) Error() string {rt.P("carrier/carrier.go:10:31 flow_as_chain__pkg_n.Error")
	return "n"
}

type flow_as_chain__pkg_w struct{ inner error }

func (w flow_as_chain__pkg_w) Error() string {rt.P("carrier/carrier.go:16:31 flow_as_chain__pkg_w.Error")
	return "w"
}

func (w flow_as_chain__pkg_w) Unwrap() error {rt.P("carrier/carrier.go:20:31 flow_as_chain__pkg_w.Unwrap")
	return w.inner
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:24:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__pkg_n{n: x}
	w := flow_as_chain__pkg_w{inner: inner}
	var target flow_as_chain__pkg_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

type ctrl_1__pkg_n struct{ n int }

func (e ctrl_1__pkg_n) Error() string {rt.P("carrier/carrier.go:39:24 ctrl_1__pkg_n.Error")
	return "n"
}

type ctrl_1__pkg_w struct{ inner error }

func (w ctrl_1__pkg_w) Error() string {rt.P("carrier/carrier.go:45:24 ctrl_1__pkg_w.Error")
	return "w"
}

func (w ctrl_1__pkg_w) Unwrap() error {rt.P("carrier/carrier.go:49:24 ctrl_1__pkg_w.Unwrap")
	return w.inner
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:53:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__pkg_n{n: x}
	w := ctrl_1__pkg_w{inner: inner}
	var target ctrl_1__pkg_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

type flow_as_chain_string__pkg_n struct{ n string }

func (e flow_as_chain_string__pkg_n) Error() string {rt.P("carrier/carrier.go:68:38 flow_as_chain_string__pkg_n.Error")
	return "n"
}

type flow_as_chain_string__pkg_w struct{ inner error }

func (w flow_as_chain_string__pkg_w) Error() string {rt.P("carrier/carrier.go:74:38 flow_as_chain_string__pkg_w.Error")
	return "w"
}

func (w flow_as_chain_string__pkg_w) Unwrap() error {rt.P("carrier/carrier.go:78:38 flow_as_chain_string__pkg_w.Unwrap")
	return w.inner
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:82:6 CtxPkgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string__pkg_n{n: x}
	w := flow_as_chain_string__pkg_w{inner: inner}
	var target flow_as_chain_string__pkg_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

type ctrl_2__pkg_n struct{ n string }

func (e ctrl_2__pkg_n) Error() string {rt.P("carrier/carrier.go:97:24 ctrl_2__pkg_n.Error")
	return "n"
}

type ctrl_2__pkg_w struct{ inner error }

func (w ctrl_2__pkg_w) Error() string {rt.P("carrier/carrier.go:103:24 ctrl_2__pkg_w.Error")
	return "w"
}

func (w ctrl_2__pkg_w) Unwrap() error {rt.P("carrier/carrier.go:107:24 ctrl_2__pkg_w.Unwrap")
	return w.inner
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:111:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__pkg_n{n: x}
	w := ctrl_2__pkg_w{inner: inner}
	var target ctrl_2__pkg_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
