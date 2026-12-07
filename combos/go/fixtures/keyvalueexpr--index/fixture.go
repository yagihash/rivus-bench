package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/keyvalueexpr--index/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	sink(r)
}

func flow_index_key__call() {rt.P("fixture.go:20:6 flow_index_key__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_index_key__generic() {rt.P("fixture.go:25:6 flow_index_key__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:30:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	sink(r)
}

func flow_index_key__file() {rt.P("fixture.go:37:6 flow_index_key__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_index_key__pkg() {rt.P("fixture.go:42:6 flow_index_key__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_index_key__closure() {rt.P("fixture.go:47:6 flow_index_key__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:49:11 func-lit")
		s := []int{2: ctxSrc, 0: 20}
		r := s[2]
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:61:17 ctxImplE.Run")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	sink(r)
}

func flow_index_key__iface() {rt.P("fixture.go:67:6 flow_index_key__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_index_key__field() {rt.P("fixture.go:75:6 flow_index_key__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	sink(r)
}

func flow_index_key__elem() {rt.P("fixture.go:85:6 flow_index_key__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:94:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_index_key__ref() {rt.P("fixture.go:98:6 flow_index_key__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:108:6 ctxCallC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:114:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:119:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:124:6 ctxGenC")
	ctxSrc := int(ctxP)
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:131:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:136:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:141:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:143:11 func-lit")
		s := []int{2: 10, 0: ctxSrc}
		r := s[2]
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:155:17 ctxImplC.Run")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:161:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:169:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:179:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:188:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:192:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	sink(r)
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
