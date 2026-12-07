package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/sliceexpr--string/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowText(v any) string {rt.P("fixture.go:14:6 flowText")
	if s, ok := v.(string); ok {
		return s
	}
	n := v.(int)
	c := byte(n)
	b := []byte{c}
	return string(b)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:24:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func flow_string_substring__call() {rt.P("fixture.go:35:6 flow_string_substring__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_string_substring__generic() {rt.P("fixture.go:40:6 flow_string_substring__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:45:6 ctxGenE")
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

func flow_string_substring__file() {rt.P("fixture.go:57:6 flow_string_substring__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_string_substring__pkg() {rt.P("fixture.go:62:6 flow_string_substring__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_string_substring__closure() {rt.P("fixture.go:67:6 flow_string_substring__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:69:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:86:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func flow_string_substring__iface() {rt.P("fixture.go:97:6 flow_string_substring__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_string_substring__field() {rt.P("fixture.go:105:6 flow_string_substring__field")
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

func flow_string_substring__elem() {rt.P("fixture.go:120:6 flow_string_substring__elem")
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

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:134:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_string_substring__ref() {rt.P("fixture.go:138:6 flow_string_substring__ref")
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:153:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:164:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:169:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:174:6 ctxGenC")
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

func ctrl_1__file() {rt.P("fixture.go:186:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:191:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:196:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:198:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:215:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:226:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:234:6 ctrl_1__field")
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

func ctrl_1__elem() {rt.P("fixture.go:249:6 ctrl_1__elem")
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

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:263:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:267:6 ctrl_1__ref")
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
	"flow_string_substring__file": flow_string_substring__file,
	"flow_string_substring__pkg": flow_string_substring__pkg,
	"flow_string_substring__closure": flow_string_substring__closure,
	"flow_string_substring__iface": flow_string_substring__iface,
	"flow_string_substring__field": flow_string_substring__field,
	"flow_string_substring__elem": flow_string_substring__elem,
	"flow_string_substring__ref": flow_string_substring__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
