package main

import (
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/sort-search/carrier"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallI(ctxSrc int) {rt.P("fixture.go:16:6 ctxCallI")
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:21:22 func-lit")
		return j >= k
	})
	sink(i)
}

func flow_search_predicate__call() {rt.P("fixture.go:27:6 flow_search_predicate__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_search_predicate__generic() {rt.P("fixture.go:32:6 flow_search_predicate__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:37:6 ctxGenI")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:43:22 func-lit")
		return j >= k
	})
	sink(i)
}

func flow_search_predicate__file() {rt.P("fixture.go:49:6 flow_search_predicate__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_search_predicate__pkg() {rt.P("fixture.go:54:6 flow_search_predicate__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_search_predicate__closure() {rt.P("fixture.go:59:6 flow_search_predicate__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:61:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		k := x & 3
		i := sort.Search(4, func(j int) bool {rt.P("fixture.go:66:23 func-lit")
			return j >= k
		})
		sink(i)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:78:17 ctxImplI.Run")
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:83:22 func-lit")
		return j >= k
	})
	sink(i)
}

func flow_search_predicate__iface() {rt.P("fixture.go:89:6 flow_search_predicate__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_search_predicate__field() {rt.P("fixture.go:97:6 flow_search_predicate__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:106:22 func-lit")
		return j >= k
	})
	sink(i)
}

func flow_search_predicate__elem() {rt.P("fixture.go:112:6 flow_search_predicate__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:120:22 func-lit")
		return j >= k
	})
	sink(i)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:126:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_search_predicate__ref() {rt.P("fixture.go:130:6 flow_search_predicate__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:139:22 func-lit")
		return j >= k
	})
	sink(i)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:145:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:150:22 func-lit")
		return j >= k
	})
	sink(i)
}

func ctrl_1__call() {rt.P("fixture.go:156:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:161:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:166:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:172:22 func-lit")
		return j >= k
	})
	sink(i)
}

func ctrl_1__file() {rt.P("fixture.go:178:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:183:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:188:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:190:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		k := x & 3
		i := sort.Search(4, func(j int) bool {rt.P("fixture.go:195:23 func-lit")
			return j >= k
		})
		sink(i)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:207:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:212:22 func-lit")
		return j >= k
	})
	sink(i)
}

func ctrl_1__iface() {rt.P("fixture.go:218:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:226:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:235:22 func-lit")
		return j >= k
	})
	sink(i)
}

func ctrl_1__elem() {rt.P("fixture.go:241:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:249:22 func-lit")
		return j >= k
	})
	sink(i)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:255:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:259:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:268:22 func-lit")
		return j >= k
	})
	sink(i)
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
