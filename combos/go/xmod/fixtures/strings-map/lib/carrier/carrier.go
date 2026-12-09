package carrier

import (
	"strings"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_map_callback__xmod_str(v int) string {rt.P("lib/carrier/carrier.go:8:6 flow_map_callback__xmod_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__xmod_out(m string) int {rt.P("lib/carrier/carrier.go:19:6 flow_map_callback__xmod_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func CtxXmodE(ctxSrc int) {rt.P("lib/carrier/carrier.go:28:6 CtxXmodE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__xmod_str(x)
	m := strings.Map(func(r rune) rune {rt.P("lib/carrier/carrier.go:33:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__xmod_out(m)
	sink(r)
}

func ctrl_1__xmod_str(v int) string {rt.P("lib/carrier/carrier.go:40:6 ctrl_1__xmod_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__xmod_out(m string) int {rt.P("lib/carrier/carrier.go:51:6 ctrl_1__xmod_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func CtxXmodC(ctxSrc int) {rt.P("lib/carrier/carrier.go:60:6 CtxXmodC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__xmod_str(x)
	m := strings.Map(func(r rune) rune {rt.P("lib/carrier/carrier.go:65:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__xmod_out(m)
	sink(r)
}

func flow_map_callback_string__xmod_str(v string) string {rt.P("lib/carrier/carrier.go:72:6 flow_map_callback_string__xmod_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__xmod_out(m string) string {rt.P("lib/carrier/carrier.go:83:6 flow_map_callback_string__xmod_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func CtxXmodSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:92:6 CtxXmodSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flow_map_callback_string__xmod_str(x)
	m := strings.Map(func(r rune) rune {rt.P("lib/carrier/carrier.go:97:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string__xmod_out(m)
	sinkString(r)
}

func ctrl_2__xmod_str(v string) string {rt.P("lib/carrier/carrier.go:104:6 ctrl_2__xmod_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2__xmod_out(m string) string {rt.P("lib/carrier/carrier.go:115:6 ctrl_2__xmod_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func CtxXmodSC(ctxSrc string) {rt.P("lib/carrier/carrier.go:124:6 CtxXmodSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := ctrl_2__xmod_str(x)
	m := strings.Map(func(r rune) rune {rt.P("lib/carrier/carrier.go:129:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_2__xmod_out(m)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
