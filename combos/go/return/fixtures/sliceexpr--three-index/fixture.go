package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	return r
}

func flow_three_keep__call() {rt.P("fixture.go:23:6 flow_three_keep__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_three_keep__generic() {rt.P("fixture.go:29:6 flow_three_keep__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:35:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	return r
}

func flow_three_keep__closure() {rt.P("fixture.go:46:6 flow_three_keep__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:48:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:65:17 ctxImplE.Run")
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	return r
}

func flow_three_keep__iface() {rt.P("fixture.go:75:6 flow_three_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:84:22 ctxBoxE.Run")
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	ctxB.f = r
}

func flow_three_keep__field() {rt.P("fixture.go:94:6 flow_three_keep__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:102:6 ctxElemE")
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	return []int{r}
}

func flow_three_keep__elem() {rt.P("fixture.go:112:6 flow_three_keep__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:119:6 ctxOutE")
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	*ctxO = r
}

func flow_three_keep__ref() {rt.P("fixture.go:129:6 flow_three_keep__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:137:6 ctxCallC")
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	return r
}

func ctrl_1__call() {rt.P("fixture.go:147:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:153:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:159:6 ctxGenC")
	ctxSrc := int(ctxP)
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:170:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:172:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:189:17 ctxImplC.Run")
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:199:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:208:22 ctxBoxC.Run")
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:218:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:226:6 ctxElemC")
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:236:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:243:6 ctxOutC")
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:253:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_three_keep__call": flow_three_keep__call,
	"flow_three_keep__generic": flow_three_keep__generic,
	"flow_three_keep__closure": flow_three_keep__closure,
	"flow_three_keep__iface": flow_three_keep__iface,
	"flow_three_keep__field": flow_three_keep__field,
	"flow_three_keep__elem": flow_three_keep__elem,
	"flow_three_keep__ref": flow_three_keep__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
