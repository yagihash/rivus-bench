package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/keyvalueexpr--index/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	return r
}

func flow_index_key__call() {rt.P("fixture.go:20:6 flow_index_key__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_index_key__generic() {rt.P("fixture.go:26:6 flow_index_key__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:32:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	return r
}

func flow_index_key__file() {rt.P("fixture.go:39:6 flow_index_key__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_index_key__pkg() {rt.P("fixture.go:45:6 flow_index_key__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_index_key__closure() {rt.P("fixture.go:51:6 flow_index_key__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:53:11 func-lit")
		s := []int{2: ctxSrc, 0: 20}
		r := s[2]
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:66:17 ctxImplE.Run")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	return r
}

func flow_index_key__iface() {rt.P("fixture.go:72:6 flow_index_key__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:81:22 ctxBoxE.Run")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	ctxB.f = r
}

func flow_index_key__field() {rt.P("fixture.go:87:6 flow_index_key__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:95:6 ctxElemE")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	return []int{r}
}

func flow_index_key__elem() {rt.P("fixture.go:101:6 flow_index_key__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:108:6 ctxOutE")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	*ctxO = r
}

func flow_index_key__ref() {rt.P("fixture.go:114:6 flow_index_key__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:122:6 ctxCallC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	return r
}

func ctrl_1__call() {rt.P("fixture.go:128:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:134:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:140:6 ctxGenC")
	ctxSrc := int(ctxP)
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	return r
}

func ctrl_1__file() {rt.P("fixture.go:147:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:153:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:159:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:161:11 func-lit")
		s := []int{2: 10, 0: ctxSrc}
		r := s[2]
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:174:17 ctxImplC.Run")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:180:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:189:22 ctxBoxC.Run")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:195:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:203:6 ctxElemC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:209:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:216:6 ctxOutC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:222:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_index_key__call": flow_index_key__call,
	"flow_index_key__generic": flow_index_key__generic,
	"flow_index_key__file": flow_index_key__file,
	"flow_index_key__pkg": flow_index_key__pkg,
	"flow_index_key__closure": flow_index_key__closure,
	"flow_index_key__iface": flow_index_key__iface,
	"flow_index_key__field": flow_index_key__field,
	"flow_index_key__elem": flow_index_key__elem,
	"flow_index_key__ref": flow_index_key__ref,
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
