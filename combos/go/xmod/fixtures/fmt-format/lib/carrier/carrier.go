package carrier

import (
	"fmt"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_fmt_format_method__xmod_f struct{ n int }

func (t flow_fmt_format_method__xmod_f) Format(f fmt.State, verb rune) {rt.P("lib/carrier/carrier.go:10:41 flow_fmt_format_method__xmod_f.Format")
	txt := flow_fmt_format_method__xmod_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__xmod_text(v int) string {rt.P("lib/carrier/carrier.go:16:6 flow_fmt_format_method__xmod_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__xmod_view(s string) int {rt.P("lib/carrier/carrier.go:20:6 flow_fmt_format_method__xmod_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:29:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__xmod_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__xmod_view(s)
	sink(r)
}

type ctrl_1__xmod_f struct{ n int }

func (t ctrl_1__xmod_f) Format(f fmt.State, verb rune) {rt.P("lib/carrier/carrier.go:41:25 ctrl_1__xmod_f.Format")
	txt := ctrl_1__xmod_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__xmod_text(v int) string {rt.P("lib/carrier/carrier.go:47:6 ctrl_1__xmod_text")
	return fmt.Sprint(v)
}

func ctrl_1__xmod_view(s string) int {rt.P("lib/carrier/carrier.go:51:6 ctrl_1__xmod_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:60:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__xmod_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__xmod_view(s)
	sink(r)
}

type flow_fmt_format_method_string__xmod_f struct{ n string }

func (t flow_fmt_format_method_string__xmod_f) Format(f fmt.State, verb rune) {rt.P("lib/carrier/carrier.go:72:48 flow_fmt_format_method_string__xmod_f.Format")
	txt := flow_fmt_format_method_string__xmod_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method_string__xmod_text(v string) string {rt.P("lib/carrier/carrier.go:78:6 flow_fmt_format_method_string__xmod_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method_string__xmod_view(s string) string {rt.P("lib/carrier/carrier.go:82:6 flow_fmt_format_method_string__xmod_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:91:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_format_method_string__xmod_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method_string__xmod_view(s)
	sinkString(r)
}

type ctrl_2__xmod_f struct{ n string }

func (t ctrl_2__xmod_f) Format(f fmt.State, verb rune) {rt.P("lib/carrier/carrier.go:103:25 ctrl_2__xmod_f.Format")
	txt := ctrl_2__xmod_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_2__xmod_text(v string) string {rt.P("lib/carrier/carrier.go:109:6 ctrl_2__xmod_text")
	return fmt.Sprint(v)
}

func ctrl_2__xmod_view(s string) string {rt.P("lib/carrier/carrier.go:113:6 ctrl_2__xmod_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:122:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__xmod_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_2__xmod_view(s)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
