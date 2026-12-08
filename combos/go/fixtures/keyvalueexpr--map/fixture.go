package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/keyvalueexpr--map/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	i := 20 & 1
	m := map[int]int{0: -5, 1: ctxSrc}
	u := 30
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func flow_map_value__call() {rt.P("fixture.go:26:6 flow_map_value__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_map_value__generic() {rt.P("fixture.go:31:6 flow_map_value__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	i := 20 & 1
	m := map[int]int{0: -5, 1: ctxSrc}
	u := 30
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func flow_map_value__file() {rt.P("fixture.go:49:6 flow_map_value__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_map_value__pkg() {rt.P("fixture.go:54:6 flow_map_value__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_map_value__closure() {rt.P("fixture.go:59:6 flow_map_value__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:61:11 func-lit")
		i := 20 & 1
		m := map[int]int{0: -5, 1: ctxSrc}
		u := 30
		_ = u
		r := m[1]
		if rt.D() {
			r = m[i]
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:79:17 ctxImplE.Run")
	i := 20 & 1
	m := map[int]int{0: -5, 1: ctxSrc}
	u := 30
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func flow_map_value__iface() {rt.P("fixture.go:91:6 flow_map_value__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_map_value__field() {rt.P("fixture.go:99:6 flow_map_value__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	i := 20 & 1
	m := map[int]int{0: -5, 1: ctxSrc}
	u := 30
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func flow_map_value__elem() {rt.P("fixture.go:115:6 flow_map_value__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	i := 20 & 1
	m := map[int]int{0: -5, 1: ctxSrc}
	u := 30
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:130:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_map_value__ref() {rt.P("fixture.go:134:6 flow_map_value__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	i := 20 & 1
	m := map[int]int{0: -5, 1: ctxSrc}
	u := 30
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:150:6 ctxCallI")
	i := ctxSrc & 1
	m := map[int]int{0: -5, 1: 10}
	u := 30
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func flow_map_key__call() {rt.P("fixture.go:162:6 flow_map_key__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_map_key__generic() {rt.P("fixture.go:167:6 flow_map_key__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:172:6 ctxGenI")
	ctxSrc := int(ctxP)
	i := ctxSrc & 1
	m := map[int]int{0: -5, 1: 10}
	u := 30
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func flow_map_key__file() {rt.P("fixture.go:185:6 flow_map_key__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_map_key__pkg() {rt.P("fixture.go:190:6 flow_map_key__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_map_key__closure() {rt.P("fixture.go:195:6 flow_map_key__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:197:11 func-lit")
		i := ctxSrc & 1
		m := map[int]int{0: -5, 1: 10}
		u := 30
		_ = u
		r := m[1]
		if rt.D() {
			r = m[i]
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:215:17 ctxImplI.Run")
	i := ctxSrc & 1
	m := map[int]int{0: -5, 1: 10}
	u := 30
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func flow_map_key__iface() {rt.P("fixture.go:227:6 flow_map_key__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_map_key__field() {rt.P("fixture.go:235:6 flow_map_key__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	i := ctxSrc & 1
	m := map[int]int{0: -5, 1: 10}
	u := 30
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func flow_map_key__elem() {rt.P("fixture.go:251:6 flow_map_key__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	i := ctxSrc & 1
	m := map[int]int{0: -5, 1: 10}
	u := 30
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:266:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_map_key__ref() {rt.P("fixture.go:270:6 flow_map_key__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	i := ctxSrc & 1
	m := map[int]int{0: -5, 1: 10}
	u := 30
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:286:6 ctxCallC")
	i := 20 & 1
	m := map[int]int{0: -5, 1: 10}
	u := ctxSrc
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:298:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:303:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:308:6 ctxGenC")
	ctxSrc := int(ctxP)
	i := 20 & 1
	m := map[int]int{0: -5, 1: 10}
	u := ctxSrc
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:321:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:326:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:331:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:333:11 func-lit")
		i := 20 & 1
		m := map[int]int{0: -5, 1: 10}
		u := ctxSrc
		_ = u
		r := m[1]
		if rt.D() {
			r = m[i]
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:351:17 ctxImplC.Run")
	i := 20 & 1
	m := map[int]int{0: -5, 1: 10}
	u := ctxSrc
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:363:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:371:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	i := 20 & 1
	m := map[int]int{0: -5, 1: 10}
	u := ctxSrc
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:387:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	i := 20 & 1
	m := map[int]int{0: -5, 1: 10}
	u := ctxSrc
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:402:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:406:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	i := 20 & 1
	m := map[int]int{0: -5, 1: 10}
	u := ctxSrc
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:422:6 ctxCallSE")
	i := 20 & 1
	m := map[int]string{0: "mark", 1: ctxSrc}
	u := "c30"
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

func flow_map_value_string__call() {rt.P("fixture.go:434:6 flow_map_value_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_map_value_string__generic() {rt.P("fixture.go:439:6 flow_map_value_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:444:6 ctxGenSE")
	ctxSrc := string(ctxP)
	i := 20 & 1
	m := map[int]string{0: "mark", 1: ctxSrc}
	u := "c30"
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

func flow_map_value_string__file() {rt.P("fixture.go:457:6 flow_map_value_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_map_value_string__pkg() {rt.P("fixture.go:462:6 flow_map_value_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_map_value_string__closure() {rt.P("fixture.go:467:6 flow_map_value_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:469:11 func-lit")
		i := 20 & 1
		m := map[int]string{0: "mark", 1: ctxSrc}
		u := "c30"
		_ = u
		r := m[1]
		if rt.D() {
			r = m[i]
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:487:18 ctxImplSE.Run")
	i := 20 & 1
	m := map[int]string{0: "mark", 1: ctxSrc}
	u := "c30"
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

func flow_map_value_string__iface() {rt.P("fixture.go:499:6 flow_map_value_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_map_value_string__field() {rt.P("fixture.go:507:6 flow_map_value_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	i := 20 & 1
	m := map[int]string{0: "mark", 1: ctxSrc}
	u := "c30"
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

func flow_map_value_string__elem() {rt.P("fixture.go:523:6 flow_map_value_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	i := 20 & 1
	m := map[int]string{0: "mark", 1: ctxSrc}
	u := "c30"
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:538:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_map_value_string__ref() {rt.P("fixture.go:542:6 flow_map_value_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	i := 20 & 1
	m := map[int]string{0: "mark", 1: ctxSrc}
	u := "c30"
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:558:6 ctxCallSC")
	i := 20 & 1
	m := map[int]string{0: "mark", 1: "c10"}
	u := ctxSrc
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:570:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:575:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:580:6 ctxGenSC")
	ctxSrc := string(ctxP)
	i := 20 & 1
	m := map[int]string{0: "mark", 1: "c10"}
	u := ctxSrc
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:593:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:598:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:603:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:605:11 func-lit")
		i := 20 & 1
		m := map[int]string{0: "mark", 1: "c10"}
		u := ctxSrc
		_ = u
		r := m[1]
		if rt.D() {
			r = m[i]
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:623:18 ctxImplSC.Run")
	i := 20 & 1
	m := map[int]string{0: "mark", 1: "c10"}
	u := ctxSrc
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:635:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:643:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	i := 20 & 1
	m := map[int]string{0: "mark", 1: "c10"}
	u := ctxSrc
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:659:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	i := 20 & 1
	m := map[int]string{0: "mark", 1: "c10"}
	u := ctxSrc
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:674:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:678:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	i := 20 & 1
	m := map[int]string{0: "mark", 1: "c10"}
	u := ctxSrc
	_ = u
	r := m[1]
	if rt.D() {
		r = m[i]
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_map_value__call": flow_map_value__call,
	"flow_map_value__generic": flow_map_value__generic,
	"flow_map_value__file": flow_map_value__file,
	"flow_map_value__pkg": flow_map_value__pkg,
	"flow_map_value__closure": flow_map_value__closure,
	"flow_map_value__iface": flow_map_value__iface,
	"flow_map_value__field": flow_map_value__field,
	"flow_map_value__elem": flow_map_value__elem,
	"flow_map_value__ref": flow_map_value__ref,
	"flow_map_key__call": flow_map_key__call,
	"flow_map_key__generic": flow_map_key__generic,
	"flow_map_key__file": flow_map_key__file,
	"flow_map_key__pkg": flow_map_key__pkg,
	"flow_map_key__closure": flow_map_key__closure,
	"flow_map_key__iface": flow_map_key__iface,
	"flow_map_key__field": flow_map_key__field,
	"flow_map_key__elem": flow_map_key__elem,
	"flow_map_key__ref": flow_map_key__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_map_value_string__call": flow_map_value_string__call,
	"flow_map_value_string__generic": flow_map_value_string__generic,
	"flow_map_value_string__file": flow_map_value_string__file,
	"flow_map_value_string__pkg": flow_map_value_string__pkg,
	"flow_map_value_string__closure": flow_map_value_string__closure,
	"flow_map_value_string__iface": flow_map_value_string__iface,
	"flow_map_value_string__field": flow_map_value_string__field,
	"flow_map_value_string__elem": flow_map_value_string__elem,
	"flow_map_value_string__ref": flow_map_value_string__ref,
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
