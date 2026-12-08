package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowText(v any) string {rt.P("carrier/carrier.go:7:6 flowText")
	if s, ok := v.(string); ok {
		return s
	}
	n := v.(int)
	c := byte(n)
	b := []byte{c}
	return string(b)
}

func CtxPkgE(ctxSrc int) int {rt.P("carrier/carrier.go:17:6 CtxPkgE")
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	return r
}

func CtxPkgC(ctxSrc int) int {rt.P("carrier/carrier.go:28:6 CtxPkgC")
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	return r
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
