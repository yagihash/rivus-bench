package carrier

import (
	"strings"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flow_map_callback__pkg_str(v int) string {rt.P("carrier/carrier.go:8:6 flow_map_callback__pkg_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__pkg_out(m string) int {rt.P("carrier/carrier.go:19:6 flow_map_callback__pkg_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func CtxPkgE(ctxSrc int) {rt.P("carrier/carrier.go:28:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__pkg_str(x)
	m := strings.Map(func(r rune) rune {rt.P("carrier/carrier.go:33:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__pkg_out(m)
	sink(r)
}

func ctrl_1__pkg_str(v int) string {rt.P("carrier/carrier.go:40:6 ctrl_1__pkg_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__pkg_out(m string) int {rt.P("carrier/carrier.go:51:6 ctrl_1__pkg_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func CtxPkgC(ctxSrc int) {rt.P("carrier/carrier.go:60:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__pkg_str(x)
	m := strings.Map(func(r rune) rune {rt.P("carrier/carrier.go:65:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__pkg_out(m)
	sink(r)
}

func flow_map_callback_string__pkg_str(v string) string {rt.P("carrier/carrier.go:72:6 flow_map_callback_string__pkg_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__pkg_out(m string) string {rt.P("carrier/carrier.go:83:6 flow_map_callback_string__pkg_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func CtxPkgSE(ctxSrc string) {rt.P("carrier/carrier.go:92:6 CtxPkgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flow_map_callback_string__pkg_str(x)
	m := strings.Map(func(r rune) rune {rt.P("carrier/carrier.go:97:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string__pkg_out(m)
	sinkString(r)
}

func ctrl_2__pkg_str(v string) string {rt.P("carrier/carrier.go:104:6 ctrl_2__pkg_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2__pkg_out(m string) string {rt.P("carrier/carrier.go:115:6 ctrl_2__pkg_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func CtxPkgSC(ctxSrc string) {rt.P("carrier/carrier.go:124:6 CtxPkgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := ctrl_2__pkg_str(x)
	m := strings.Map(func(r rune) rune {rt.P("carrier/carrier.go:129:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_2__pkg_out(m)
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
