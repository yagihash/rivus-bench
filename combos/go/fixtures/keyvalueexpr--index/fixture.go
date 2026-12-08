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

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:202:6 ctxCallSE")
	s := []string{2: ctxSrc, 0: "c20"}
	r := s[2]
	sinkString(r)
}

func flow_index_key_string__call() {rt.P("fixture.go:208:6 flow_index_key_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_index_key_string__generic() {rt.P("fixture.go:213:6 flow_index_key_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:218:6 ctxGenSE")
	ctxSrc := string(ctxP)
	s := []string{2: ctxSrc, 0: "c20"}
	r := s[2]
	sinkString(r)
}

func flow_index_key_string__file() {rt.P("fixture.go:225:6 flow_index_key_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_index_key_string__pkg() {rt.P("fixture.go:230:6 flow_index_key_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_index_key_string__closure() {rt.P("fixture.go:235:6 flow_index_key_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:237:11 func-lit")
		s := []string{2: ctxSrc, 0: "c20"}
		r := s[2]
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:249:18 ctxImplSE.Run")
	s := []string{2: ctxSrc, 0: "c20"}
	r := s[2]
	sinkString(r)
}

func flow_index_key_string__iface() {rt.P("fixture.go:255:6 flow_index_key_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_index_key_string__field() {rt.P("fixture.go:263:6 flow_index_key_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := []string{2: ctxSrc, 0: "c20"}
	r := s[2]
	sinkString(r)
}

func flow_index_key_string__elem() {rt.P("fixture.go:273:6 flow_index_key_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	s := []string{2: ctxSrc, 0: "c20"}
	r := s[2]
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:282:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_index_key_string__ref() {rt.P("fixture.go:286:6 flow_index_key_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := []string{2: ctxSrc, 0: "c20"}
	r := s[2]
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:296:6 ctxCallSC")
	s := []string{2: "c10", 0: ctxSrc}
	r := s[2]
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:302:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:307:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:312:6 ctxGenSC")
	ctxSrc := string(ctxP)
	s := []string{2: "c10", 0: ctxSrc}
	r := s[2]
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:319:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:324:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:329:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:331:11 func-lit")
		s := []string{2: "c10", 0: ctxSrc}
		r := s[2]
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:343:18 ctxImplSC.Run")
	s := []string{2: "c10", 0: ctxSrc}
	r := s[2]
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:349:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:357:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := []string{2: "c10", 0: ctxSrc}
	r := s[2]
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:367:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	s := []string{2: "c10", 0: ctxSrc}
	r := s[2]
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:376:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:380:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := []string{2: "c10", 0: ctxSrc}
	r := s[2]
	sinkString(r)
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
	"flow_index_key_string__call": flow_index_key_string__call,
	"flow_index_key_string__generic": flow_index_key_string__generic,
	"flow_index_key_string__file": flow_index_key_string__file,
	"flow_index_key_string__pkg": flow_index_key_string__pkg,
	"flow_index_key_string__closure": flow_index_key_string__closure,
	"flow_index_key_string__iface": flow_index_key_string__iface,
	"flow_index_key_string__field": flow_index_key_string__field,
	"flow_index_key_string__elem": flow_index_key_string__elem,
	"flow_index_key_string__ref": flow_index_key_string__ref,
	"ctrl_2__call": ctrl_2__call,
	"ctrl_2__generic": ctrl_2__generic,
	"ctrl_2__file": ctrl_2__file,
	"ctrl_2__pkg": ctrl_2__pkg,
	"ctrl_2__closure": ctrl_2__closure,
	"ctrl_2__iface": ctrl_2__iface,
	"ctrl_2__field": ctrl_2__field,
	"ctrl_2__elem": ctrl_2__elem,
	"ctrl_2__ref": ctrl_2__ref,
}
