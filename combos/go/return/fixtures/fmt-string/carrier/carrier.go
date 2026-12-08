package carrier

import (
	"fmt"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_fmt_string_method__pkg_s struct{ n int }

func (t flow_fmt_string_method__pkg_s) String() string {rt.P("carrier/carrier.go:10:40 flow_fmt_string_method__pkg_s.String")
	txt := flow_fmt_string_method__pkg_text(t.n)
	return "s" + txt
}

func flow_fmt_string_method__pkg_text(v int) string {rt.P("carrier/carrier.go:15:6 flow_fmt_string_method__pkg_text")
	return fmt.Sprint(v)
}

func flow_fmt_string_method__pkg_view(s string) int {rt.P("carrier/carrier.go:19:6 flow_fmt_string_method__pkg_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:28:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_string_method__pkg_s{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_string_method__pkg_view(s)
	return r
}

type ctrl_1__pkg_s struct{ n int }

func (t ctrl_1__pkg_s) String() string {rt.P("carrier/carrier.go:40:24 ctrl_1__pkg_s.String")
	txt := ctrl_1__pkg_text(t.n)
	return "s" + txt
}

func ctrl_1__pkg_text(v int) string {rt.P("carrier/carrier.go:45:6 ctrl_1__pkg_text")
	return fmt.Sprint(v)
}

func ctrl_1__pkg_view(s string) int {rt.P("carrier/carrier.go:49:6 ctrl_1__pkg_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:58:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__pkg_s{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__pkg_view(s)
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
