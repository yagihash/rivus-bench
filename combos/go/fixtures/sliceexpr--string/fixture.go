package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowText(v any) string {rt.P("fixture.go:13:6 flowText")
	if s, ok := v.(string); ok {
		return s
	}
	n := v.(int)
	c := byte(n)
	b := []byte{c}
	return string(b)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:23:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func flow_string_substring__call() {rt.P("fixture.go:34:6 flow_string_substring__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_string_substring__generic() {rt.P("fixture.go:39:6 flow_string_substring__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:44:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func flow_string_substring__closure() {rt.P("fixture.go:56:6 flow_string_substring__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:58:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := flowText(x)
		n := len(s)
		t := s[n-1:n]
		r := int(t[0])
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:75:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func flow_string_substring__iface() {rt.P("fixture.go:86:6 flow_string_substring__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_string_substring__field() {rt.P("fixture.go:94:6 flow_string_substring__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func flow_string_substring__elem() {rt.P("fixture.go:109:6 flow_string_substring__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:123:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_string_substring__ref() {rt.P("fixture.go:127:6 flow_string_substring__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:142:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:153:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:158:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:163:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctrl_1__closure() {rt.P("fixture.go:175:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:177:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := flowText(x)
		n := len(s)
		t := s[n-1:n]
		r := int(t[0])
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:194:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:205:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:213:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:228:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:242:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:246:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_string_substring__call": flow_string_substring__call,
	"flow_string_substring__generic": flow_string_substring__generic,
	"flow_string_substring__closure": flow_string_substring__closure,
	"flow_string_substring__iface": flow_string_substring__iface,
	"flow_string_substring__field": flow_string_substring__field,
	"flow_string_substring__elem": flow_string_substring__elem,
	"flow_string_substring__ref": flow_string_substring__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
