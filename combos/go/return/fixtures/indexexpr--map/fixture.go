package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/indexexpr--map/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	m := map[int]int{0: ctxSrc, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	return r
}

func flow_map_elem__call() {rt.P("fixture.go:32:6 flow_map_elem__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_map_elem__generic() {rt.P("fixture.go:38:6 flow_map_elem__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:44:6 ctxGenE")
	ctxSrc := int(ctxP)
	m := map[int]int{0: ctxSrc, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	return r
}

func flow_map_elem__file() {rt.P("fixture.go:63:6 flow_map_elem__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_map_elem__pkg() {rt.P("fixture.go:69:6 flow_map_elem__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_map_elem__closure() {rt.P("fixture.go:75:6 flow_map_elem__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:77:11 func-lit")
		m := map[int]int{0: ctxSrc, 1: 0}
		i := 20 & 1
		n := map[int]int{}
		j := 30 & 1
		u := 40
		_ = u
		n[j] = -5
		r := m[0]
		if rt.D() {
			r = m[i]
		}
		if rt.D() {
			r = n[0]
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:102:17 ctxImplE.Run")
	m := map[int]int{0: ctxSrc, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	return r
}

func flow_map_elem__iface() {rt.P("fixture.go:120:6 flow_map_elem__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:129:22 ctxBoxE.Run")
	m := map[int]int{0: ctxSrc, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	ctxB.f = r
}

func flow_map_elem__field() {rt.P("fixture.go:147:6 flow_map_elem__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:155:6 ctxElemE")
	m := map[int]int{0: ctxSrc, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	return []int{r}
}

func flow_map_elem__elem() {rt.P("fixture.go:173:6 flow_map_elem__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:180:6 ctxOutE")
	m := map[int]int{0: ctxSrc, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	*ctxO = r
}

func flow_map_elem__ref() {rt.P("fixture.go:198:6 flow_map_elem__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:206:6 ctxCallI")
	m := map[int]int{0: 10, 1: 0}
	i := ctxSrc & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	return r
}

func flow_map_read_key__call() {rt.P("fixture.go:224:6 flow_map_read_key__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_map_read_key__generic() {rt.P("fixture.go:230:6 flow_map_read_key__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:236:6 ctxGenI")
	ctxSrc := int(ctxP)
	m := map[int]int{0: 10, 1: 0}
	i := ctxSrc & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	return r
}

func flow_map_read_key__file() {rt.P("fixture.go:255:6 flow_map_read_key__file")
	ctxS := source()
	ctxR := ctxFileI(ctxS)
	sink(ctxR)
}

func flow_map_read_key__pkg() {rt.P("fixture.go:261:6 flow_map_read_key__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgI(ctxS)
	sink(ctxR)
}

func flow_map_read_key__closure() {rt.P("fixture.go:267:6 flow_map_read_key__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:269:11 func-lit")
		m := map[int]int{0: 10, 1: 0}
		i := ctxSrc & 1
		n := map[int]int{}
		j := 30 & 1
		u := 40
		_ = u
		n[j] = -5
		r := m[0]
		if rt.D() {
			r = m[i]
		}
		if rt.D() {
			r = n[0]
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:294:17 ctxImplI.Run")
	m := map[int]int{0: 10, 1: 0}
	i := ctxSrc & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	return r
}

func flow_map_read_key__iface() {rt.P("fixture.go:312:6 flow_map_read_key__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:321:22 ctxBoxI.Run")
	m := map[int]int{0: 10, 1: 0}
	i := ctxSrc & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	ctxB.f = r
}

func flow_map_read_key__field() {rt.P("fixture.go:339:6 flow_map_read_key__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:347:6 ctxElemI")
	m := map[int]int{0: 10, 1: 0}
	i := ctxSrc & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	return []int{r}
}

func flow_map_read_key__elem() {rt.P("fixture.go:365:6 flow_map_read_key__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:372:6 ctxOutI")
	m := map[int]int{0: 10, 1: 0}
	i := ctxSrc & 1
	n := map[int]int{}
	j := 30 & 1
	u := 40
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	*ctxO = r
}

func flow_map_read_key__ref() {rt.P("fixture.go:390:6 flow_map_read_key__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:398:6 ctxCallC")
	m := map[int]int{0: 10, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:416:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:422:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:428:6 ctxGenC")
	ctxSrc := int(ctxP)
	m := map[int]int{0: 10, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	return r
}

func ctrl_1__file() {rt.P("fixture.go:447:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:453:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:459:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:461:11 func-lit")
		m := map[int]int{0: 10, 1: 0}
		i := 20 & 1
		n := map[int]int{}
		j := 30 & 1
		u := ctxSrc
		_ = u
		n[j] = -5
		r := m[0]
		if rt.D() {
			r = m[i]
		}
		if rt.D() {
			r = n[0]
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:486:17 ctxImplC.Run")
	m := map[int]int{0: 10, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:504:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:513:22 ctxBoxC.Run")
	m := map[int]int{0: 10, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:531:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:539:6 ctxElemC")
	m := map[int]int{0: 10, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:557:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:564:6 ctxOutC")
	m := map[int]int{0: 10, 1: 0}
	i := 20 & 1
	n := map[int]int{}
	j := 30 & 1
	u := ctxSrc
	_ = u
	n[j] = -5
	r := m[0]
	if rt.D() {
		r = m[i]
	}
	if rt.D() {
		r = n[0]
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:582:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_map_elem__call": flow_map_elem__call,
	"flow_map_elem__generic": flow_map_elem__generic,
	"flow_map_elem__file": flow_map_elem__file,
	"flow_map_elem__pkg": flow_map_elem__pkg,
	"flow_map_elem__closure": flow_map_elem__closure,
	"flow_map_elem__iface": flow_map_elem__iface,
	"flow_map_elem__field": flow_map_elem__field,
	"flow_map_elem__elem": flow_map_elem__elem,
	"flow_map_elem__ref": flow_map_elem__ref,
	"flow_map_read_key__call": flow_map_read_key__call,
	"flow_map_read_key__generic": flow_map_read_key__generic,
	"flow_map_read_key__file": flow_map_read_key__file,
	"flow_map_read_key__pkg": flow_map_read_key__pkg,
	"flow_map_read_key__closure": flow_map_read_key__closure,
	"flow_map_read_key__iface": flow_map_read_key__iface,
	"flow_map_read_key__field": flow_map_read_key__field,
	"flow_map_read_key__elem": flow_map_read_key__elem,
	"flow_map_read_key__ref": flow_map_read_key__ref,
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
