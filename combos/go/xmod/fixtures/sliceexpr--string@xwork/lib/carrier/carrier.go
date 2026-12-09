package carrier

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func flowText(v any) string {rt.P("lib/carrier/carrier.go:7:6 flowText")
	if s, ok := v.(string); ok {
		return s
	}
	n := v.(int)
	c := byte(n)
	b := []byte{c}
	return string(b)
}

func CtxXworkE(ctxSrc int) {rt.P("lib/carrier/carrier.go:17:6 CtxXworkE")
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func CtxXworkSE(ctxSrc string) {rt.P("lib/carrier/carrier.go:28:6 CtxXworkSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := string(t[0])
	sinkString(r)
}

func sink(v int) { rt.Sink(v) }
func sinkString(v string) { rt.SinkString(v) }
