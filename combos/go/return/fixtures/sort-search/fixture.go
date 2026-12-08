package main

import (
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/sort-search/carrier"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:16:6 ctxCallI")
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:21:22 func-lit")
		return j >= k
	})
	return i
}

func flow_search_predicate__call() {rt.P("fixture.go:27:6 flow_search_predicate__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_search_predicate__generic() {rt.P("fixture.go:33:6 flow_search_predicate__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:39:6 ctxGenI")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:45:22 func-lit")
		return j >= k
	})
	return i
}

func flow_search_predicate__file() {rt.P("fixture.go:51:6 flow_search_predicate__file")
	ctxS := source()
	ctxR := ctxFileI(ctxS)
	sink(ctxR)
}

func flow_search_predicate__pkg() {rt.P("fixture.go:57:6 flow_search_predicate__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgI(ctxS)
	sink(ctxR)
}

func flow_search_predicate__closure() {rt.P("fixture.go:63:6 flow_search_predicate__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:65:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		k := x & 3
		i := sort.Search(4, func(j int) bool {rt.P("fixture.go:70:23 func-lit")
			return j >= k
		})
		return i
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:83:17 ctxImplI.Run")
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:88:22 func-lit")
		return j >= k
	})
	return i
}

func flow_search_predicate__iface() {rt.P("fixture.go:94:6 flow_search_predicate__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:103:22 ctxBoxI.Run")
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:108:22 func-lit")
		return j >= k
	})
	ctxB.f = i
}

func flow_search_predicate__field() {rt.P("fixture.go:114:6 flow_search_predicate__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:122:6 ctxElemI")
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:127:22 func-lit")
		return j >= k
	})
	return []int{i}
}

func flow_search_predicate__elem() {rt.P("fixture.go:133:6 flow_search_predicate__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:140:6 ctxOutI")
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:145:22 func-lit")
		return j >= k
	})
	*ctxO = i
}

func flow_search_predicate__ref() {rt.P("fixture.go:151:6 flow_search_predicate__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:159:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:164:22 func-lit")
		return j >= k
	})
	return i
}

func ctrl_1__call() {rt.P("fixture.go:170:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:176:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:182:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:188:22 func-lit")
		return j >= k
	})
	return i
}

func ctrl_1__file() {rt.P("fixture.go:194:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:200:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:206:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:208:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		k := x & 3
		i := sort.Search(4, func(j int) bool {rt.P("fixture.go:213:23 func-lit")
			return j >= k
		})
		return i
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:226:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:231:22 func-lit")
		return j >= k
	})
	return i
}

func ctrl_1__iface() {rt.P("fixture.go:237:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:246:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:251:22 func-lit")
		return j >= k
	})
	ctxB.f = i
}

func ctrl_1__field() {rt.P("fixture.go:257:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:265:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:270:22 func-lit")
		return j >= k
	})
	return []int{i}
}

func ctrl_1__elem() {rt.P("fixture.go:276:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:283:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:288:22 func-lit")
		return j >= k
	})
	*ctxO = i
}

func ctrl_1__ref() {rt.P("fixture.go:294:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_search_predicate__call": flow_search_predicate__call,
	"flow_search_predicate__generic": flow_search_predicate__generic,
	"flow_search_predicate__file": flow_search_predicate__file,
	"flow_search_predicate__pkg": flow_search_predicate__pkg,
	"flow_search_predicate__closure": flow_search_predicate__closure,
	"flow_search_predicate__iface": flow_search_predicate__iface,
	"flow_search_predicate__field": flow_search_predicate__field,
	"flow_search_predicate__elem": flow_search_predicate__elem,
	"flow_search_predicate__ref": flow_search_predicate__ref,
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
