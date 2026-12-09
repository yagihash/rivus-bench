package carrier

import (
	"fmt"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_fmt_gostring_method__xmod_gs struct{ n int }

func (t flow_fmt_gostring_method__xmod_gs) GoString() string {rt.P("lib/carrier/carrier.go:10:44 flow_fmt_gostring_method__xmod_gs.GoString")
	txt := flow_fmt_gostring_method__xmod_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__xmod_text(v int) string {rt.P("lib/carrier/carrier.go:15:6 flow_fmt_gostring_method__xmod_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__xmod_view(s string) int {rt.P("lib/carrier/carrier.go:19:6 flow_fmt_gostring_method__xmod_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:28:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__xmod_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__xmod_view(s)
	sink(r)
}

type ctrl_1__xmod_gs struct{ n int }

func (t ctrl_1__xmod_gs) GoString() string {rt.P("lib/carrier/carrier.go:40:26 ctrl_1__xmod_gs.GoString")
	txt := ctrl_1__xmod_text(t.n)
	return "g" + txt
}

func ctrl_1__xmod_text(v int) string {rt.P("lib/carrier/carrier.go:45:6 ctrl_1__xmod_text")
	return fmt.Sprint(v)
}

func ctrl_1__xmod_view(s string) int {rt.P("lib/carrier/carrier.go:49:6 ctrl_1__xmod_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:58:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__xmod_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__xmod_view(s)
	sink(r)
}

type flow_fmt_gostring_method_string__xmod_gs struct{ n string }

func (t flow_fmt_gostring_method_string__xmod_gs) GoString() string {rt.P("lib/carrier/carrier.go:70:51 flow_fmt_gostring_method_string__xmod_gs.GoString")
	txt := flow_fmt_gostring_method_string__xmod_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string__xmod_text(v string) string {rt.P("lib/carrier/carrier.go:75:6 flow_fmt_gostring_method_string__xmod_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string__xmod_view(s string) string {rt.P("lib/carrier/carrier.go:79:6 flow_fmt_gostring_method_string__xmod_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:88:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_gostring_method_string__xmod_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_string__xmod_view(s)
	sinkString(r)
}

type ctrl_2__xmod_gs struct{ n string }

func (t ctrl_2__xmod_gs) GoString() string {rt.P("lib/carrier/carrier.go:100:26 ctrl_2__xmod_gs.GoString")
	txt := ctrl_2__xmod_text(t.n)
	return "g" + txt
}

func ctrl_2__xmod_text(v string) string {rt.P("lib/carrier/carrier.go:105:6 ctrl_2__xmod_text")
	return fmt.Sprint(v)
}

func ctrl_2__xmod_view(s string) string {rt.P("lib/carrier/carrier.go:109:6 ctrl_2__xmod_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:118:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__xmod_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_2__xmod_view(s)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
