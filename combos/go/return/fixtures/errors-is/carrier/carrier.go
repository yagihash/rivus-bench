package carrier

import (
	"errors"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_is_method__pkg_is struct{ n int }

func (e flow_is_method__pkg_is) Error() string {rt.P("carrier/carrier.go:10:33 flow_is_method__pkg_is.Error")
	return "is"
}

func (e flow_is_method__pkg_is) Is(t error) bool {rt.P("carrier/carrier.go:14:33 flow_is_method__pkg_is.Is")
	return flow_is_method__pkg_odd(e.n)
}

func flow_is_method__pkg_odd(v any) bool {rt.P("carrier/carrier.go:18:6 flow_is_method__pkg_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func CtxPkgI(ctxSrc int) int {rt.P("carrier/carrier.go:28:6 CtxPkgI")
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__pkg_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	return r
}

type ctrl_1__pkg_is struct{ n int }

func (e ctrl_1__pkg_is) Error() string {rt.P("carrier/carrier.go:44:25 ctrl_1__pkg_is.Error")
	return "is"
}

func (e ctrl_1__pkg_is) Is(t error) bool {rt.P("carrier/carrier.go:48:25 ctrl_1__pkg_is.Is")
	return ctrl_1__pkg_odd(e.n)
}

func ctrl_1__pkg_odd(v any) bool {rt.P("carrier/carrier.go:52:6 ctrl_1__pkg_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:62:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__pkg_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
