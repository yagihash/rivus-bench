package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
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
	return r
}

func flow_map_first__call() {rt.P("fixture.go:29:6 flow_map_first__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_map_first__generic() {rt.P("fixture.go:35:6 flow_map_first__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:41:6 ctxGenE")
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
	return r
}

func flow_map_first__closure() {rt.P("fixture.go:58:6 flow_map_first__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:60:11 func-lit")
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
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:83:17 ctxImplE.Run")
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
	return r
}

func flow_map_first__iface() {rt.P("fixture.go:99:6 flow_map_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:108:22 ctxBoxE.Run")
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
	ctxB.f = r
}

func flow_map_first__field() {rt.P("fixture.go:124:6 flow_map_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:132:6 ctxElemE")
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
	return []int{r}
}

func flow_map_first__elem() {rt.P("fixture.go:148:6 flow_map_first__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:155:6 ctxOutE")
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
	*ctxO = r
}

func flow_map_first__ref() {rt.P("fixture.go:171:6 flow_map_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:179:6 ctxCallC")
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
	return r
}

func ctrl_1__call() {rt.P("fixture.go:195:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:201:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:207:6 ctxGenC")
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
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:224:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:226:11 func-lit")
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
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:249:17 ctxImplC.Run")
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
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:265:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:274:22 ctxBoxC.Run")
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
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:290:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:298:6 ctxElemC")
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
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:314:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:321:6 ctxOutC")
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
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:337:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_map_first__call": flow_map_first__call,
	"flow_map_first__generic": flow_map_first__generic,
	"flow_map_first__closure": flow_map_first__closure,
	"flow_map_first__iface": flow_map_first__iface,
	"flow_map_first__field": flow_map_first__field,
	"flow_map_first__elem": flow_map_first__elem,
	"flow_map_first__ref": flow_map_first__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
