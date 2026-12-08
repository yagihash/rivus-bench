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

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:28:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__pkg_str(x)
	m := strings.Map(func(r rune) rune {rt.P("carrier/carrier.go:33:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__pkg_out(m)
	return r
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

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:60:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__pkg_str(x)
	m := strings.Map(func(r rune) rune {rt.P("carrier/carrier.go:65:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__pkg_out(m)
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
