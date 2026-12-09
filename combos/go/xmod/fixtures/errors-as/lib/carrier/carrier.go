package carrier

import (
	"errors"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_as_chain__xmod_n struct{ n int }

func (e flow_as_chain__xmod_n) Error() string {rt.P("lib/carrier/carrier.go:10:32 flow_as_chain__xmod_n.Error")
	return "n"
}

type flow_as_chain__xmod_w struct{ inner error }

func (w flow_as_chain__xmod_w) Error() string {rt.P("lib/carrier/carrier.go:16:32 flow_as_chain__xmod_w.Error")
	return "w"
}

func (w flow_as_chain__xmod_w) Unwrap() error {rt.P("lib/carrier/carrier.go:20:32 flow_as_chain__xmod_w.Unwrap")
	return w.inner
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:24:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__xmod_n{n: x}
	w := flow_as_chain__xmod_w{inner: inner}
	var target flow_as_chain__xmod_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

type ctrl_1__xmod_n struct{ n int }

func (e ctrl_1__xmod_n) Error() string {rt.P("lib/carrier/carrier.go:39:25 ctrl_1__xmod_n.Error")
	return "n"
}

type ctrl_1__xmod_w struct{ inner error }

func (w ctrl_1__xmod_w) Error() string {rt.P("lib/carrier/carrier.go:45:25 ctrl_1__xmod_w.Error")
	return "w"
}

func (w ctrl_1__xmod_w) Unwrap() error {rt.P("lib/carrier/carrier.go:49:25 ctrl_1__xmod_w.Unwrap")
	return w.inner
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:53:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__xmod_n{n: x}
	w := ctrl_1__xmod_w{inner: inner}
	var target ctrl_1__xmod_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

type flow_as_chain_string__xmod_n struct{ n string }

func (e flow_as_chain_string__xmod_n) Error() string {rt.P("lib/carrier/carrier.go:68:39 flow_as_chain_string__xmod_n.Error")
	return "n"
}

type flow_as_chain_string__xmod_w struct{ inner error }

func (w flow_as_chain_string__xmod_w) Error() string {rt.P("lib/carrier/carrier.go:74:39 flow_as_chain_string__xmod_w.Error")
	return "w"
}

func (w flow_as_chain_string__xmod_w) Unwrap() error {rt.P("lib/carrier/carrier.go:78:39 flow_as_chain_string__xmod_w.Unwrap")
	return w.inner
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:82:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string__xmod_n{n: x}
	w := flow_as_chain_string__xmod_w{inner: inner}
	var target flow_as_chain_string__xmod_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

type ctrl_2__xmod_n struct{ n string }

func (e ctrl_2__xmod_n) Error() string {rt.P("lib/carrier/carrier.go:97:25 ctrl_2__xmod_n.Error")
	return "n"
}

type ctrl_2__xmod_w struct{ inner error }

func (w ctrl_2__xmod_w) Error() string {rt.P("lib/carrier/carrier.go:103:25 ctrl_2__xmod_w.Error")
	return "w"
}

func (w ctrl_2__xmod_w) Unwrap() error {rt.P("lib/carrier/carrier.go:107:25 ctrl_2__xmod_w.Unwrap")
	return w.inner
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:111:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__xmod_n{n: x}
	w := ctrl_2__xmod_w{inner: inner}
	var target ctrl_2__xmod_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
