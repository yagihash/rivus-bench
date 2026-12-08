package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/rangestmt--string/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowAsStringint(v int) string {rt.P("fixture.go:14:6 flowAsStringint")
	b := byte(v & 127)
	return string([]byte{b})
}

func flowAsStringstring(v string) string {rt.P("fixture.go:19:6 flowAsStringstring")
	return v
}

func flowAddRuneint(r int, ch rune) int {rt.P("fixture.go:23:6 flowAddRuneint")
	return int(ch)
}

func flowAddRunestring(r string, ch rune) string {rt.P("fixture.go:27:6 flowAddRunestring")
	return r + string(ch)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:31:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func flow_string_rune__call() {rt.P("fixture.go:43:6 flow_string_rune__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_string_rune__generic() {rt.P("fixture.go:48:6 flow_string_rune__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:53:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func flow_string_rune__file() {rt.P("fixture.go:66:6 flow_string_rune__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_string_rune__pkg() {rt.P("fixture.go:71:6 flow_string_rune__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_string_rune__closure() {rt.P("fixture.go:76:6 flow_string_rune__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:78:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := flowAsStringint(x)
		r := 0
		for _, ch := range s {
			r = flowAddRuneint(r, ch)
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:96:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func flow_string_rune__iface() {rt.P("fixture.go:108:6 flow_string_rune__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_string_rune__field() {rt.P("fixture.go:116:6 flow_string_rune__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func flow_string_rune__elem() {rt.P("fixture.go:132:6 flow_string_rune__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:147:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_string_rune__ref() {rt.P("fixture.go:151:6 flow_string_rune__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:167:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:179:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:184:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:189:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:202:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:207:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:212:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:214:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := flowAsStringint(x)
		r := 0
		for _, ch := range s {
			r = flowAddRuneint(r, ch)
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:232:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:244:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:252:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:268:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:283:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:287:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:303:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func flow_string_rune_string__call() {rt.P("fixture.go:315:6 flow_string_rune_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_string_rune_string__generic() {rt.P("fixture.go:320:6 flow_string_rune_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:325:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func flow_string_rune_string__file() {rt.P("fixture.go:338:6 flow_string_rune_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_string_rune_string__pkg() {rt.P("fixture.go:343:6 flow_string_rune_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_string_rune_string__closure() {rt.P("fixture.go:348:6 flow_string_rune_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:350:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		s := flowAsStringstring(x)
		r := ""
		for _, ch := range s {
			r = flowAddRunestring(r, ch)
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:368:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func flow_string_rune_string__iface() {rt.P("fixture.go:380:6 flow_string_rune_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_string_rune_string__field() {rt.P("fixture.go:388:6 flow_string_rune_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func flow_string_rune_string__elem() {rt.P("fixture.go:404:6 flow_string_rune_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:419:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_string_rune_string__ref() {rt.P("fixture.go:423:6 flow_string_rune_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:439:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:451:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:456:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:461:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:474:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:479:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:484:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:486:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		s := flowAsStringstring(x)
		r := ""
		for _, ch := range s {
			r = flowAddRunestring(r, ch)
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:504:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:516:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:524:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:540:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:555:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:559:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_string_rune__call": flow_string_rune__call,
	"flow_string_rune__generic": flow_string_rune__generic,
	"flow_string_rune__file": flow_string_rune__file,
	"flow_string_rune__pkg": flow_string_rune__pkg,
	"flow_string_rune__closure": flow_string_rune__closure,
	"flow_string_rune__iface": flow_string_rune__iface,
	"flow_string_rune__field": flow_string_rune__field,
	"flow_string_rune__elem": flow_string_rune__elem,
	"flow_string_rune__ref": flow_string_rune__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_string_rune_string__call": flow_string_rune_string__call,
	"flow_string_rune_string__generic": flow_string_rune_string__generic,
	"flow_string_rune_string__file": flow_string_rune_string__file,
	"flow_string_rune_string__pkg": flow_string_rune_string__pkg,
	"flow_string_rune_string__closure": flow_string_rune_string__closure,
	"flow_string_rune_string__iface": flow_string_rune_string__iface,
	"flow_string_rune_string__field": flow_string_rune_string__field,
	"flow_string_rune_string__elem": flow_string_rune_string__elem,
	"flow_string_rune_string__ref": flow_string_rune_string__ref,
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
