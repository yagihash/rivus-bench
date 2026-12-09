package carrier

import (
	"fmt"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_fmt_error_method__xwork_e struct{ n int }

func (t flow_fmt_error_method__xwork_e) Error() string {rt.P("lib/carrier/carrier.go:10:41 flow_fmt_error_method__xwork_e.Error")
	txt := flow_fmt_error_method__xwork_text(t.n)
	return "e" + txt
}

func flow_fmt_error_method__xwork_text(v int) string {rt.P("lib/carrier/carrier.go:15:6 flow_fmt_error_method__xwork_text")
	return fmt.Sprint(v)
}

func flow_fmt_error_method__xwork_view(s string) int {rt.P("lib/carrier/carrier.go:19:6 flow_fmt_error_method__xwork_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:28:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_error_method__xwork_e{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_error_method__xwork_view(s)
	sink(r)
}

type flow_fmt_error_method_string__xwork_e struct{ n string }

func (t flow_fmt_error_method_string__xwork_e) Error() string {rt.P("lib/carrier/carrier.go:40:48 flow_fmt_error_method_string__xwork_e.Error")
	txt := flow_fmt_error_method_string__xwork_text(t.n)
	return "e" + txt
}

func flow_fmt_error_method_string__xwork_text(v string) string {rt.P("lib/carrier/carrier.go:45:6 flow_fmt_error_method_string__xwork_text")
	return fmt.Sprint(v)
}

func flow_fmt_error_method_string__xwork_view(s string) string {rt.P("lib/carrier/carrier.go:49:6 flow_fmt_error_method_string__xwork_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:58:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_error_method_string__xwork_e{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_error_method_string__xwork_view(s)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
