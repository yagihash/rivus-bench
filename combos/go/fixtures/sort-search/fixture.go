package main

import (
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallI(ctxSrc int) {rt.P("fixture.go:15:6 ctxCallI")
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:20:22 func-lit")
		return j >= k
	})
	sink(i)
}

func flow_search_predicate__call() {rt.P("fixture.go:26:6 flow_search_predicate__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_search_predicate__generic() {rt.P("fixture.go:31:6 flow_search_predicate__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:36:6 ctxGenI")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:42:22 func-lit")
		return j >= k
	})
	sink(i)
}

func flow_search_predicate__closure() {rt.P("fixture.go:48:6 flow_search_predicate__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:50:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		k := x & 3
		i := sort.Search(4, func(j int) bool {rt.P("fixture.go:55:23 func-lit")
			return j >= k
		})
		sink(i)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:67:17 ctxImplI.Run")
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:72:22 func-lit")
		return j >= k
	})
	sink(i)
}

func flow_search_predicate__iface() {rt.P("fixture.go:78:6 flow_search_predicate__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_search_predicate__field() {rt.P("fixture.go:86:6 flow_search_predicate__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:95:22 func-lit")
		return j >= k
	})
	sink(i)
}

func flow_search_predicate__elem() {rt.P("fixture.go:101:6 flow_search_predicate__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:109:22 func-lit")
		return j >= k
	})
	sink(i)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:115:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_search_predicate__ref() {rt.P("fixture.go:119:6 flow_search_predicate__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:128:22 func-lit")
		return j >= k
	})
	sink(i)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:134:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:139:22 func-lit")
		return j >= k
	})
	sink(i)
}

func ctrl_1__call() {rt.P("fixture.go:145:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:150:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:155:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:161:22 func-lit")
		return j >= k
	})
	sink(i)
}

func ctrl_1__closure() {rt.P("fixture.go:167:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:169:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		k := x & 3
		i := sort.Search(4, func(j int) bool {rt.P("fixture.go:174:23 func-lit")
			return j >= k
		})
		sink(i)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:186:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:191:22 func-lit")
		return j >= k
	})
	sink(i)
}

func ctrl_1__iface() {rt.P("fixture.go:197:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:205:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:214:22 func-lit")
		return j >= k
	})
	sink(i)
}

func ctrl_1__elem() {rt.P("fixture.go:220:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:228:22 func-lit")
		return j >= k
	})
	sink(i)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:234:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:238:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:247:22 func-lit")
		return j >= k
	})
	sink(i)
}

var flowVariants = map[string]func(){
	"flow_search_predicate__call": flow_search_predicate__call,
	"flow_search_predicate__generic": flow_search_predicate__generic,
	"flow_search_predicate__closure": flow_search_predicate__closure,
	"flow_search_predicate__iface": flow_search_predicate__iface,
	"flow_search_predicate__field": flow_search_predicate__field,
	"flow_search_predicate__elem": flow_search_predicate__elem,
	"flow_search_predicate__ref": flow_search_predicate__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
