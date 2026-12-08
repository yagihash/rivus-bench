package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/exprstmt--builtin/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func flow_delete_rest__call() {rt.P("fixture.go:21:6 flow_delete_rest__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_delete_rest__generic() {rt.P("fixture.go:26:6 flow_delete_rest__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:31:6 ctxGenE")
	ctxSrc := int(ctxP)
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func flow_delete_rest__file() {rt.P("fixture.go:39:6 flow_delete_rest__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_delete_rest__pkg() {rt.P("fixture.go:44:6 flow_delete_rest__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_delete_rest__closure() {rt.P("fixture.go:49:6 flow_delete_rest__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:51:11 func-lit")
		m := map[int]int{0: 10, 1: ctxSrc}
		delete(m, 0)
		r := m[0] + m[1]
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:64:17 ctxImplE.Run")
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func flow_delete_rest__iface() {rt.P("fixture.go:71:6 flow_delete_rest__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_delete_rest__field() {rt.P("fixture.go:79:6 flow_delete_rest__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func flow_delete_rest__elem() {rt.P("fixture.go:90:6 flow_delete_rest__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:100:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_delete_rest__ref() {rt.P("fixture.go:104:6 flow_delete_rest__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:115:6 ctxCallC")
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:122:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:127:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:132:6 ctxGenC")
	ctxSrc := int(ctxP)
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:140:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:145:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:150:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:152:11 func-lit")
		m := map[int]int{0: ctxSrc, 1: 20}
		delete(m, 0)
		r := m[0] + m[1]
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:165:17 ctxImplC.Run")
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:172:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:180:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:191:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:201:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:205:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:216:6 ctxCallSE")
	m := map[int]string{0: "c10", 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func flow_delete_rest_string__call() {rt.P("fixture.go:223:6 flow_delete_rest_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_delete_rest_string__generic() {rt.P("fixture.go:228:6 flow_delete_rest_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:233:6 ctxGenSE")
	ctxSrc := string(ctxP)
	m := map[int]string{0: "c10", 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func flow_delete_rest_string__file() {rt.P("fixture.go:241:6 flow_delete_rest_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_delete_rest_string__pkg() {rt.P("fixture.go:246:6 flow_delete_rest_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_delete_rest_string__closure() {rt.P("fixture.go:251:6 flow_delete_rest_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:253:11 func-lit")
		m := map[int]string{0: "c10", 1: ctxSrc}
		delete(m, 0)
		r := m[0] + m[1]
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:266:18 ctxImplSE.Run")
	m := map[int]string{0: "c10", 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func flow_delete_rest_string__iface() {rt.P("fixture.go:273:6 flow_delete_rest_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_delete_rest_string__field() {rt.P("fixture.go:281:6 flow_delete_rest_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	m := map[int]string{0: "c10", 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func flow_delete_rest_string__elem() {rt.P("fixture.go:292:6 flow_delete_rest_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	m := map[int]string{0: "c10", 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:302:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_delete_rest_string__ref() {rt.P("fixture.go:306:6 flow_delete_rest_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	m := map[int]string{0: "c10", 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:317:6 ctxCallSC")
	m := map[int]string{0: ctxSrc, 1: "c20"}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:324:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:329:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:334:6 ctxGenSC")
	ctxSrc := string(ctxP)
	m := map[int]string{0: ctxSrc, 1: "c20"}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:342:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:347:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:352:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:354:11 func-lit")
		m := map[int]string{0: ctxSrc, 1: "c20"}
		delete(m, 0)
		r := m[0] + m[1]
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:367:18 ctxImplSC.Run")
	m := map[int]string{0: ctxSrc, 1: "c20"}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:374:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:382:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	m := map[int]string{0: ctxSrc, 1: "c20"}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:393:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	m := map[int]string{0: ctxSrc, 1: "c20"}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:403:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:407:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	m := map[int]string{0: ctxSrc, 1: "c20"}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_delete_rest__call": flow_delete_rest__call,
	"flow_delete_rest__generic": flow_delete_rest__generic,
	"flow_delete_rest__file": flow_delete_rest__file,
	"flow_delete_rest__pkg": flow_delete_rest__pkg,
	"flow_delete_rest__closure": flow_delete_rest__closure,
	"flow_delete_rest__iface": flow_delete_rest__iface,
	"flow_delete_rest__field": flow_delete_rest__field,
	"flow_delete_rest__elem": flow_delete_rest__elem,
	"flow_delete_rest__ref": flow_delete_rest__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_delete_rest_string__call": flow_delete_rest_string__call,
	"flow_delete_rest_string__generic": flow_delete_rest_string__generic,
	"flow_delete_rest_string__file": flow_delete_rest_string__file,
	"flow_delete_rest_string__pkg": flow_delete_rest_string__pkg,
	"flow_delete_rest_string__closure": flow_delete_rest_string__closure,
	"flow_delete_rest_string__iface": flow_delete_rest_string__iface,
	"flow_delete_rest_string__field": flow_delete_rest_string__field,
	"flow_delete_rest_string__elem": flow_delete_rest_string__elem,
	"flow_delete_rest_string__ref": flow_delete_rest_string__ref,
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
