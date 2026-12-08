package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/sliceexpr--string/carrier"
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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:24:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	return r
}

func flow_string_substring__call() {rt.P("fixture.go:35:6 flow_string_substring__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_string_substring__generic() {rt.P("fixture.go:41:6 flow_string_substring__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:47:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	return r
}

func flow_string_substring__file() {rt.P("fixture.go:59:6 flow_string_substring__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_string_substring__pkg() {rt.P("fixture.go:65:6 flow_string_substring__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_string_substring__closure() {rt.P("fixture.go:71:6 flow_string_substring__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:73:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := flowText(x)
		n := len(s)
		t := s[n-1:n]
		r := int(t[0])
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:91:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	return r
}

func flow_string_substring__iface() {rt.P("fixture.go:102:6 flow_string_substring__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:111:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	ctxB.f = r
}

func flow_string_substring__field() {rt.P("fixture.go:122:6 flow_string_substring__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:130:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	return []int{r}
}

func flow_string_substring__elem() {rt.P("fixture.go:141:6 flow_string_substring__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:148:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	*ctxO = r
}

func flow_string_substring__ref() {rt.P("fixture.go:159:6 flow_string_substring__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:167:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	return r
}

func ctrl_1__call() {rt.P("fixture.go:178:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:184:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:190:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	return r
}

func ctrl_1__file() {rt.P("fixture.go:202:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:208:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:214:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:216:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := flowText(x)
		n := len(s)
		t := s[n-1:n]
		r := int(t[0])
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:234:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:245:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:254:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:265:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:273:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:284:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:291:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:302:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
