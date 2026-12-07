package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/compositelit--map/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	m := map[int]int{0: ctxSrc, 1: 20}
	n := m
	c := 30
	u := 40
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func flow_map_first__call() {rt.P("fixture.go:30:6 flow_map_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_map_first__generic() {rt.P("fixture.go:35:6 flow_map_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:40:6 ctxGenE")
	ctxSrc := int(ctxP)
	m := map[int]int{0: ctxSrc, 1: 20}
	n := m
	c := 30
	u := 40
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func flow_map_first__file() {rt.P("fixture.go:57:6 flow_map_first__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_map_first__pkg() {rt.P("fixture.go:62:6 flow_map_first__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_map_first__closure() {rt.P("fixture.go:67:6 flow_map_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:69:11 func-lit")
		m := map[int]int{0: ctxSrc, 1: 20}
		n := m
		c := 30
		u := 40
		_ = u
		if rt.D() {
			n[0] = c
		}
		r := m[0]
		if rt.D() {
			r = m[1]
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:91:17 ctxImplE.Run")
	m := map[int]int{0: ctxSrc, 1: 20}
	n := m
	c := 30
	u := 40
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func flow_map_first__iface() {rt.P("fixture.go:107:6 flow_map_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_map_first__field() {rt.P("fixture.go:115:6 flow_map_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	m := map[int]int{0: ctxSrc, 1: 20}
	n := m
	c := 30
	u := 40
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func flow_map_first__elem() {rt.P("fixture.go:135:6 flow_map_first__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	m := map[int]int{0: ctxSrc, 1: 20}
	n := m
	c := 30
	u := 40
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:154:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_map_first__ref() {rt.P("fixture.go:158:6 flow_map_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	m := map[int]int{0: ctxSrc, 1: 20}
	n := m
	c := 30
	u := 40
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:178:6 ctxCallC")
	m := map[int]int{0: 10, 1: 20}
	n := m
	c := 30
	u := ctxSrc
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:194:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:199:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:204:6 ctxGenC")
	ctxSrc := int(ctxP)
	m := map[int]int{0: 10, 1: 20}
	n := m
	c := 30
	u := ctxSrc
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:221:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:226:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:231:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:233:11 func-lit")
		m := map[int]int{0: 10, 1: 20}
		n := m
		c := 30
		u := ctxSrc
		_ = u
		if rt.D() {
			n[0] = c
		}
		r := m[0]
		if rt.D() {
			r = m[1]
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:255:17 ctxImplC.Run")
	m := map[int]int{0: 10, 1: 20}
	n := m
	c := 30
	u := ctxSrc
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:271:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:279:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	m := map[int]int{0: 10, 1: 20}
	n := m
	c := 30
	u := ctxSrc
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:299:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	m := map[int]int{0: 10, 1: 20}
	n := m
	c := 30
	u := ctxSrc
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:318:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:322:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	m := map[int]int{0: 10, 1: 20}
	n := m
	c := 30
	u := ctxSrc
	_ = u
	if rt.D() {
		n[0] = c
	}
	r := m[0]
	if rt.D() {
		r = m[1]
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_map_first__call": flow_map_first__call,
	"flow_map_first__generic": flow_map_first__generic,
	"flow_map_first__file": flow_map_first__file,
	"flow_map_first__pkg": flow_map_first__pkg,
	"flow_map_first__closure": flow_map_first__closure,
	"flow_map_first__iface": flow_map_first__iface,
	"flow_map_first__field": flow_map_first__field,
	"flow_map_first__elem": flow_map_first__elem,
	"flow_map_first__ref": flow_map_first__ref,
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
