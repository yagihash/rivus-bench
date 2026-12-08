package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	return r
}

func flow_index_key__call() {rt.P("fixture.go:19:6 flow_index_key__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_index_key__generic() {rt.P("fixture.go:25:6 flow_index_key__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:31:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	return r
}

func flow_index_key__closure() {rt.P("fixture.go:38:6 flow_index_key__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:40:11 func-lit")
		s := []int{2: ctxSrc, 0: 20}
		r := s[2]
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:53:17 ctxImplE.Run")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	return r
}

func flow_index_key__iface() {rt.P("fixture.go:59:6 flow_index_key__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:68:22 ctxBoxE.Run")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	ctxB.f = r
}

func flow_index_key__field() {rt.P("fixture.go:74:6 flow_index_key__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:82:6 ctxElemE")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	return []int{r}
}

func flow_index_key__elem() {rt.P("fixture.go:88:6 flow_index_key__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:95:6 ctxOutE")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	*ctxO = r
}

func flow_index_key__ref() {rt.P("fixture.go:101:6 flow_index_key__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:109:6 ctxCallC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	return r
}

func ctrl_1__call() {rt.P("fixture.go:115:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:121:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:127:6 ctxGenC")
	ctxSrc := int(ctxP)
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:134:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:136:11 func-lit")
		s := []int{2: 10, 0: ctxSrc}
		r := s[2]
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:149:17 ctxImplC.Run")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:155:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:164:22 ctxBoxC.Run")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:170:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:178:6 ctxElemC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:184:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:191:6 ctxOutC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:197:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_index_key__call": flow_index_key__call,
	"flow_index_key__generic": flow_index_key__generic,
	"flow_index_key__closure": flow_index_key__closure,
	"flow_index_key__iface": flow_index_key__iface,
	"flow_index_key__field": flow_index_key__field,
	"flow_index_key__elem": flow_index_key__elem,
	"flow_index_key__ref": flow_index_key__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
