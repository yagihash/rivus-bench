package carrier

import (
	"fmt"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_fmt_format_method__xwork_f struct{ n int }

func (t flow_fmt_format_method__xwork_f) Format(f fmt.State, verb rune) {rt.P("lib/carrier/carrier.go:10:42 flow_fmt_format_method__xwork_f.Format")
	txt := flow_fmt_format_method__xwork_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__xwork_text(v int) string {rt.P("lib/carrier/carrier.go:16:6 flow_fmt_format_method__xwork_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__xwork_view(s string) int {rt.P("lib/carrier/carrier.go:20:6 flow_fmt_format_method__xwork_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:29:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__xwork_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__xwork_view(s)
	sink(r)
}

type flow_fmt_format_method_string__xwork_f struct{ n string }

func (t flow_fmt_format_method_string__xwork_f) Format(f fmt.State, verb rune) {rt.P("lib/carrier/carrier.go:41:49 flow_fmt_format_method_string__xwork_f.Format")
	txt := flow_fmt_format_method_string__xwork_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method_string__xwork_text(v string) string {rt.P("lib/carrier/carrier.go:47:6 flow_fmt_format_method_string__xwork_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method_string__xwork_view(s string) string {rt.P("lib/carrier/carrier.go:51:6 flow_fmt_format_method_string__xwork_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:60:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_format_method_string__xwork_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method_string__xwork_view(s)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
