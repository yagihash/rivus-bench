package carrier

import (
	"fmt"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type flow_fmt_gostring_method__pkg_gs struct{ n int }

func (t flow_fmt_gostring_method__pkg_gs) GoString() string {rt.P("carrier/carrier.go:10:43 flow_fmt_gostring_method__pkg_gs.GoString")
	txt := flow_fmt_gostring_method__pkg_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__pkg_text(v int) string {rt.P("carrier/carrier.go:15:6 flow_fmt_gostring_method__pkg_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__pkg_view(s string) int {rt.P("carrier/carrier.go:19:6 flow_fmt_gostring_method__pkg_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:28:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__pkg_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__pkg_view(s)
	sink(r)
}

type ctrl_1__pkg_gs struct{ n int }

func (t ctrl_1__pkg_gs) GoString() string {rt.P("carrier/carrier.go:40:25 ctrl_1__pkg_gs.GoString")
	txt := ctrl_1__pkg_text(t.n)
	return "g" + txt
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

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:58:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__pkg_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__pkg_view(s)
	sink(r)
}

type flow_fmt_gostring_method_string__pkg_gs struct{ n string }

func (t flow_fmt_gostring_method_string__pkg_gs) GoString() string {rt.P("carrier/carrier.go:70:50 flow_fmt_gostring_method_string__pkg_gs.GoString")
	txt := flow_fmt_gostring_method_string__pkg_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string__pkg_text(v string) string {rt.P("carrier/carrier.go:75:6 flow_fmt_gostring_method_string__pkg_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string__pkg_view(s string) string {rt.P("carrier/carrier.go:79:6 flow_fmt_gostring_method_string__pkg_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:88:6 CtxPkgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_gostring_method_string__pkg_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_string__pkg_view(s)
	sinkString(r)
}

type ctrl_2__pkg_gs struct{ n string }

func (t ctrl_2__pkg_gs) GoString() string {rt.P("carrier/carrier.go:100:25 ctrl_2__pkg_gs.GoString")
	txt := ctrl_2__pkg_text(t.n)
	return "g" + txt
}

func ctrl_2__pkg_text(v string) string {rt.P("carrier/carrier.go:105:6 ctrl_2__pkg_text")
	return fmt.Sprint(v)
}

func ctrl_2__pkg_view(s string) string {rt.P("carrier/carrier.go:109:6 ctrl_2__pkg_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:118:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__pkg_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_2__pkg_view(s)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
