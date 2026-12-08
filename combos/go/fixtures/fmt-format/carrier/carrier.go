package carrier

import (
	"fmt"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_fmt_format_method__pkg_f struct{ n int }

func (t flow_fmt_format_method__pkg_f) Format(f fmt.State, verb rune) {rt.P("carrier/carrier.go:10:40 flow_fmt_format_method__pkg_f.Format")
	txt := flow_fmt_format_method__pkg_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__pkg_text(v int) string {rt.P("carrier/carrier.go:16:6 flow_fmt_format_method__pkg_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__pkg_view(s string) int {rt.P("carrier/carrier.go:20:6 flow_fmt_format_method__pkg_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:29:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__pkg_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__pkg_view(s)
	sink(r)
}

type ctrl_1__pkg_f struct{ n int }

func (t ctrl_1__pkg_f) Format(f fmt.State, verb rune) {rt.P("carrier/carrier.go:41:24 ctrl_1__pkg_f.Format")
	txt := ctrl_1__pkg_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__pkg_text(v int) string {rt.P("carrier/carrier.go:47:6 ctrl_1__pkg_text")
	return fmt.Sprint(v)
}

func ctrl_1__pkg_view(s string) int {rt.P("carrier/carrier.go:51:6 ctrl_1__pkg_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:60:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__pkg_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__pkg_view(s)
	sink(r)
}

type flow_fmt_format_method_string__pkg_f struct{ n string }

func (t flow_fmt_format_method_string__pkg_f) Format(f fmt.State, verb rune) {rt.P("carrier/carrier.go:72:47 flow_fmt_format_method_string__pkg_f.Format")
	txt := flow_fmt_format_method_string__pkg_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method_string__pkg_text(v string) string {rt.P("carrier/carrier.go:78:6 flow_fmt_format_method_string__pkg_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method_string__pkg_view(s string) string {rt.P("carrier/carrier.go:82:6 flow_fmt_format_method_string__pkg_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:91:6 CtxPkgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_format_method_string__pkg_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method_string__pkg_view(s)
	sinkString(r)
}

type ctrl_2__pkg_f struct{ n string }

func (t ctrl_2__pkg_f) Format(f fmt.State, verb rune) {rt.P("carrier/carrier.go:103:24 ctrl_2__pkg_f.Format")
	txt := ctrl_2__pkg_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_2__pkg_text(v string) string {rt.P("carrier/carrier.go:109:6 ctrl_2__pkg_text")
	return fmt.Sprint(v)
}

func ctrl_2__pkg_view(s string) string {rt.P("carrier/carrier.go:113:6 ctrl_2__pkg_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:122:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__pkg_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_2__pkg_view(s)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
