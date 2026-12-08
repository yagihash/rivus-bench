package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/sliceexpr--three-index/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	return r
}

func flow_three_keep__call() {rt.P("fixture.go:24:6 flow_three_keep__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_three_keep__generic() {rt.P("fixture.go:30:6 flow_three_keep__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	return r
}

func flow_three_keep__file() {rt.P("fixture.go:47:6 flow_three_keep__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_three_keep__pkg() {rt.P("fixture.go:53:6 flow_three_keep__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_three_keep__closure() {rt.P("fixture.go:59:6 flow_three_keep__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:61:11 func-lit")
		s := []int{10, ctxSrc}
		t := s[0:1:1]
		c := 30
		t = append(t, c)
		_ = t
		r := s[1]
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:78:17 ctxImplE.Run")
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	return r
}

func flow_three_keep__iface() {rt.P("fixture.go:88:6 flow_three_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:97:22 ctxBoxE.Run")
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	ctxB.f = r
}

func flow_three_keep__field() {rt.P("fixture.go:107:6 flow_three_keep__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:115:6 ctxElemE")
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	return []int{r}
}

func flow_three_keep__elem() {rt.P("fixture.go:125:6 flow_three_keep__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:132:6 ctxOutE")
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	*ctxO = r
}

func flow_three_keep__ref() {rt.P("fixture.go:142:6 flow_three_keep__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:150:6 ctxCallC")
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	return r
}

func ctrl_1__call() {rt.P("fixture.go:160:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:166:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:172:6 ctxGenC")
	ctxSrc := int(ctxP)
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	return r
}

func ctrl_1__file() {rt.P("fixture.go:183:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:189:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:195:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:197:11 func-lit")
		s := []int{10, 20}
		t := s[0:1:1]
		c := ctxSrc
		t = append(t, c)
		_ = t
		r := s[1]
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:214:17 ctxImplC.Run")
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:224:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:233:22 ctxBoxC.Run")
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:243:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:251:6 ctxElemC")
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:261:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:268:6 ctxOutC")
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:278:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_three_keep__call": flow_three_keep__call,
	"flow_three_keep__generic": flow_three_keep__generic,
	"flow_three_keep__file": flow_three_keep__file,
	"flow_three_keep__pkg": flow_three_keep__pkg,
	"flow_three_keep__closure": flow_three_keep__closure,
	"flow_three_keep__iface": flow_three_keep__iface,
	"flow_three_keep__field": flow_three_keep__field,
	"flow_three_keep__elem": flow_three_keep__elem,
	"flow_three_keep__ref": flow_three_keep__ref,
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
