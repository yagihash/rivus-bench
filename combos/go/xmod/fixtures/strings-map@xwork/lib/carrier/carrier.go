package carrier

import (
	"strings"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_map_callback__xwork_str(v int) string {rt.P("lib/carrier/carrier.go:8:6 flow_map_callback__xwork_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__xwork_out(m string) int {rt.P("lib/carrier/carrier.go:19:6 flow_map_callback__xwork_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:28:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__xwork_str(x)
	m := strings.Map(func(r rune) rune {rt.P("lib/carrier/carrier.go:33:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__xwork_out(m)
	sink(r)
}

func flow_map_callback_string__xwork_str(v string) string {rt.P("lib/carrier/carrier.go:40:6 flow_map_callback_string__xwork_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__xwork_out(m string) string {rt.P("lib/carrier/carrier.go:51:6 flow_map_callback_string__xwork_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:60:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flow_map_callback_string__xwork_str(x)
	m := strings.Map(func(r rune) rune {rt.P("lib/carrier/carrier.go:65:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string__xwork_out(m)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
