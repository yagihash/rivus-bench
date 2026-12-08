package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/indexexpr--slice/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func flow_slice_elem__call() {rt.P("fixture.go:26:6 flow_slice_elem__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_slice_elem__generic() {rt.P("fixture.go:32:6 flow_slice_elem__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:38:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func flow_slice_elem__file() {rt.P("fixture.go:51:6 flow_slice_elem__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_slice_elem__pkg() {rt.P("fixture.go:57:6 flow_slice_elem__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_slice_elem__closure() {rt.P("fixture.go:63:6 flow_slice_elem__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:65:11 func-lit")
		s := []int{ctxSrc, -5}
		i := 20 & 1
		u := 30
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:84:17 ctxImplE.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func flow_slice_elem__iface() {rt.P("fixture.go:96:6 flow_slice_elem__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:105:22 ctxBoxE.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	ctxB.f = r
}

func flow_slice_elem__field() {rt.P("fixture.go:117:6 flow_slice_elem__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:125:6 ctxElemE")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return []int{r}
}

func flow_slice_elem__elem() {rt.P("fixture.go:137:6 flow_slice_elem__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:144:6 ctxOutE")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	*ctxO = r
}

func flow_slice_elem__ref() {rt.P("fixture.go:156:6 flow_slice_elem__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:164:6 ctxCallI")
	s := []int{10, -5}
	i := ctxSrc & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func flow_slice_index__call() {rt.P("fixture.go:176:6 flow_slice_index__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_slice_index__generic() {rt.P("fixture.go:182:6 flow_slice_index__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:188:6 ctxGenI")
	ctxSrc := int(ctxP)
	s := []int{10, -5}
	i := ctxSrc & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func flow_slice_index__file() {rt.P("fixture.go:201:6 flow_slice_index__file")
	ctxS := source()
	ctxR := ctxFileI(ctxS)
	sink(ctxR)
}

func flow_slice_index__pkg() {rt.P("fixture.go:207:6 flow_slice_index__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgI(ctxS)
	sink(ctxR)
}

func flow_slice_index__closure() {rt.P("fixture.go:213:6 flow_slice_index__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:215:11 func-lit")
		s := []int{10, -5}
		i := ctxSrc & 1
		u := 30
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:234:17 ctxImplI.Run")
	s := []int{10, -5}
	i := ctxSrc & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func flow_slice_index__iface() {rt.P("fixture.go:246:6 flow_slice_index__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:255:22 ctxBoxI.Run")
	s := []int{10, -5}
	i := ctxSrc & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	ctxB.f = r
}

func flow_slice_index__field() {rt.P("fixture.go:267:6 flow_slice_index__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:275:6 ctxElemI")
	s := []int{10, -5}
	i := ctxSrc & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return []int{r}
}

func flow_slice_index__elem() {rt.P("fixture.go:287:6 flow_slice_index__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:294:6 ctxOutI")
	s := []int{10, -5}
	i := ctxSrc & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	*ctxO = r
}

func flow_slice_index__ref() {rt.P("fixture.go:306:6 flow_slice_index__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:314:6 ctxCallC")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:326:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:332:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:338:6 ctxGenC")
	ctxSrc := int(ctxP)
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func ctrl_1__file() {rt.P("fixture.go:351:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:357:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:363:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:365:11 func-lit")
		s := []int{10, -5}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:384:17 ctxImplC.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:396:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:405:22 ctxBoxC.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:417:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:425:6 ctxElemC")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:437:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:444:6 ctxOutC")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:456:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_slice_elem__call": flow_slice_elem__call,
	"flow_slice_elem__generic": flow_slice_elem__generic,
	"flow_slice_elem__file": flow_slice_elem__file,
	"flow_slice_elem__pkg": flow_slice_elem__pkg,
	"flow_slice_elem__closure": flow_slice_elem__closure,
	"flow_slice_elem__iface": flow_slice_elem__iface,
	"flow_slice_elem__field": flow_slice_elem__field,
	"flow_slice_elem__elem": flow_slice_elem__elem,
	"flow_slice_elem__ref": flow_slice_elem__ref,
	"flow_slice_index__call": flow_slice_index__call,
	"flow_slice_index__generic": flow_slice_index__generic,
	"flow_slice_index__file": flow_slice_index__file,
	"flow_slice_index__pkg": flow_slice_index__pkg,
	"flow_slice_index__closure": flow_slice_index__closure,
	"flow_slice_index__iface": flow_slice_index__iface,
	"flow_slice_index__field": flow_slice_index__field,
	"flow_slice_index__elem": flow_slice_index__elem,
	"flow_slice_index__ref": flow_slice_index__ref,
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
