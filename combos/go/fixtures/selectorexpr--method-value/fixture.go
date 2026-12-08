package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/selectorexpr--method-value/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc_flow_bound_receiver__call struct{ base int }

func (a flowAcc_flow_bound_receiver__call) add(n int) int {rt.P("fixture.go:16:44 flowAcc_flow_bound_receiver__call.add")
	return a.base + n
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:20:6 ctxCallE")
	acc := flowAcc_flow_bound_receiver__call{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func flow_bound_receiver__call() {rt.P("fixture.go:29:6 flow_bound_receiver__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowAcc_flow_bound_receiver__generic struct{ base int }

func (a flowAcc_flow_bound_receiver__generic) add(n int) int {rt.P("fixture.go:36:47 flowAcc_flow_bound_receiver__generic.add")
	return a.base + n
}

func flow_bound_receiver__generic() {rt.P("fixture.go:40:6 flow_bound_receiver__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:45:6 ctxGenE")
	ctxSrc := int(ctxP)
	acc := flowAcc_flow_bound_receiver__generic{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_flow_bound_receiver__file struct{ base int }

func (a flowAcc_flow_bound_receiver__file) add(n int) int {rt.P("fixture.go:57:44 flowAcc_flow_bound_receiver__file.add")
	return a.base + n
}

func flow_bound_receiver__file() {rt.P("fixture.go:61:6 flow_bound_receiver__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_bound_receiver__pkg() {rt.P("fixture.go:66:6 flow_bound_receiver__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flowAcc_flow_bound_receiver__closure struct{ base int }

func (a flowAcc_flow_bound_receiver__closure) add(n int) int {rt.P("fixture.go:73:47 flowAcc_flow_bound_receiver__closure.add")
	return a.base + n
}

func flow_bound_receiver__closure() {rt.P("fixture.go:77:6 flow_bound_receiver__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:79:11 func-lit")
		acc := flowAcc_flow_bound_receiver__closure{base: ctxSrc}
		f := acc.add
		acc.base = 20
		n := 30
		r := f(n)
		sink(r)
	}
	ctxCl()
}

type flowAcc_flow_bound_receiver__iface struct{ base int }

func (a flowAcc_flow_bound_receiver__iface) add(n int) int {rt.P("fixture.go:92:45 flowAcc_flow_bound_receiver__iface.add")
	return a.base + n
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:100:17 ctxImplE.Run")
	acc := flowAcc_flow_bound_receiver__iface{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func flow_bound_receiver__iface() {rt.P("fixture.go:109:6 flow_bound_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_bound_receiver__field struct{ base int }

func (a flowAcc_flow_bound_receiver__field) add(n int) int {rt.P("fixture.go:117:45 flowAcc_flow_bound_receiver__field.add")
	return a.base + n
}

type ctxBoxE struct{ f int }

func flow_bound_receiver__field() {rt.P("fixture.go:123:6 flow_bound_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	acc := flowAcc_flow_bound_receiver__field{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_flow_bound_receiver__elem struct{ base int }

func (a flowAcc_flow_bound_receiver__elem) add(n int) int {rt.P("fixture.go:138:44 flowAcc_flow_bound_receiver__elem.add")
	return a.base + n
}

func flow_bound_receiver__elem() {rt.P("fixture.go:142:6 flow_bound_receiver__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	acc := flowAcc_flow_bound_receiver__elem{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_flow_bound_receiver__ref struct{ base int }

func (a flowAcc_flow_bound_receiver__ref) add(n int) int {rt.P("fixture.go:156:43 flowAcc_flow_bound_receiver__ref.add")
	return a.base + n
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:160:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_bound_receiver__ref() {rt.P("fixture.go:164:6 flow_bound_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	acc := flowAcc_flow_bound_receiver__ref{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_ctrl_1__call struct{ base int }

func (a flowAcc_ctrl_1__call) add(n int) int {rt.P("fixture.go:179:31 flowAcc_ctrl_1__call.add")
	return a.base + n
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:183:6 ctxCallC")
	acc := flowAcc_ctrl_1__call{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:192:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowAcc_ctrl_1__generic struct{ base int }

func (a flowAcc_ctrl_1__generic) add(n int) int {rt.P("fixture.go:199:34 flowAcc_ctrl_1__generic.add")
	return a.base + n
}

func ctrl_1__generic() {rt.P("fixture.go:203:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:208:6 ctxGenC")
	ctxSrc := int(ctxP)
	acc := flowAcc_ctrl_1__generic{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_ctrl_1__file struct{ base int }

func (a flowAcc_ctrl_1__file) add(n int) int {rt.P("fixture.go:220:31 flowAcc_ctrl_1__file.add")
	return a.base + n
}

func ctrl_1__file() {rt.P("fixture.go:224:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:229:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type flowAcc_ctrl_1__closure struct{ base int }

func (a flowAcc_ctrl_1__closure) add(n int) int {rt.P("fixture.go:236:34 flowAcc_ctrl_1__closure.add")
	return a.base + n
}

func ctrl_1__closure() {rt.P("fixture.go:240:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:242:11 func-lit")
		acc := flowAcc_ctrl_1__closure{base: 10}
		f := acc.add
		acc.base = ctxSrc
		n := 30
		r := f(n)
		sink(r)
	}
	ctxCl()
}

type flowAcc_ctrl_1__iface struct{ base int }

func (a flowAcc_ctrl_1__iface) add(n int) int {rt.P("fixture.go:255:32 flowAcc_ctrl_1__iface.add")
	return a.base + n
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:263:17 ctxImplC.Run")
	acc := flowAcc_ctrl_1__iface{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:272:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_1__field struct{ base int }

func (a flowAcc_ctrl_1__field) add(n int) int {rt.P("fixture.go:280:32 flowAcc_ctrl_1__field.add")
	return a.base + n
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:286:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	acc := flowAcc_ctrl_1__field{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_ctrl_1__elem struct{ base int }

func (a flowAcc_ctrl_1__elem) add(n int) int {rt.P("fixture.go:301:31 flowAcc_ctrl_1__elem.add")
	return a.base + n
}

func ctrl_1__elem() {rt.P("fixture.go:305:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	acc := flowAcc_ctrl_1__elem{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_ctrl_1__ref struct{ base int }

func (a flowAcc_ctrl_1__ref) add(n int) int {rt.P("fixture.go:319:30 flowAcc_ctrl_1__ref.add")
	return a.base + n
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:323:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:327:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	acc := flowAcc_ctrl_1__ref{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

type flowAcc_flow_bound_receiver_string__call struct{ base string }

func (a flowAcc_flow_bound_receiver_string__call) add(n string) string {rt.P("fixture.go:342:51 flowAcc_flow_bound_receiver_string__call.add")
	return a.base + n
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:346:6 ctxCallSE")
	acc := flowAcc_flow_bound_receiver_string__call{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func flow_bound_receiver_string__call() {rt.P("fixture.go:355:6 flow_bound_receiver_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

type flowAcc_flow_bound_receiver_string__generic struct{ base string }

func (a flowAcc_flow_bound_receiver_string__generic) add(n string) string {rt.P("fixture.go:362:54 flowAcc_flow_bound_receiver_string__generic.add")
	return a.base + n
}

func flow_bound_receiver_string__generic() {rt.P("fixture.go:366:6 flow_bound_receiver_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:371:6 ctxGenSE")
	ctxSrc := string(ctxP)
	acc := flowAcc_flow_bound_receiver_string__generic{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

type flowAcc_flow_bound_receiver_string__file struct{ base string }

func (a flowAcc_flow_bound_receiver_string__file) add(n string) string {rt.P("fixture.go:383:51 flowAcc_flow_bound_receiver_string__file.add")
	return a.base + n
}

func flow_bound_receiver_string__file() {rt.P("fixture.go:387:6 flow_bound_receiver_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_bound_receiver_string__pkg() {rt.P("fixture.go:392:6 flow_bound_receiver_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

type flowAcc_flow_bound_receiver_string__closure struct{ base string }

func (a flowAcc_flow_bound_receiver_string__closure) add(n string) string {rt.P("fixture.go:399:54 flowAcc_flow_bound_receiver_string__closure.add")
	return a.base + n
}

func flow_bound_receiver_string__closure() {rt.P("fixture.go:403:6 flow_bound_receiver_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:405:11 func-lit")
		acc := flowAcc_flow_bound_receiver_string__closure{base: ctxSrc}
		f := acc.add
		acc.base = "c20"
		n := "c30"
		r := f(n)
		sinkString(r)
	}
	ctxCl()
}

type flowAcc_flow_bound_receiver_string__iface struct{ base string }

func (a flowAcc_flow_bound_receiver_string__iface) add(n string) string {rt.P("fixture.go:418:52 flowAcc_flow_bound_receiver_string__iface.add")
	return a.base + n
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:426:18 ctxImplSE.Run")
	acc := flowAcc_flow_bound_receiver_string__iface{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func flow_bound_receiver_string__iface() {rt.P("fixture.go:435:6 flow_bound_receiver_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_bound_receiver_string__field struct{ base string }

func (a flowAcc_flow_bound_receiver_string__field) add(n string) string {rt.P("fixture.go:443:52 flowAcc_flow_bound_receiver_string__field.add")
	return a.base + n
}

type ctxBoxSE struct{ f string }

func flow_bound_receiver_string__field() {rt.P("fixture.go:449:6 flow_bound_receiver_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	acc := flowAcc_flow_bound_receiver_string__field{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

type flowAcc_flow_bound_receiver_string__elem struct{ base string }

func (a flowAcc_flow_bound_receiver_string__elem) add(n string) string {rt.P("fixture.go:464:51 flowAcc_flow_bound_receiver_string__elem.add")
	return a.base + n
}

func flow_bound_receiver_string__elem() {rt.P("fixture.go:468:6 flow_bound_receiver_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	acc := flowAcc_flow_bound_receiver_string__elem{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

type flowAcc_flow_bound_receiver_string__ref struct{ base string }

func (a flowAcc_flow_bound_receiver_string__ref) add(n string) string {rt.P("fixture.go:482:50 flowAcc_flow_bound_receiver_string__ref.add")
	return a.base + n
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:486:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_bound_receiver_string__ref() {rt.P("fixture.go:490:6 flow_bound_receiver_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	acc := flowAcc_flow_bound_receiver_string__ref{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

type flowAcc_ctrl_2__call struct{ base string }

func (a flowAcc_ctrl_2__call) add(n string) string {rt.P("fixture.go:505:31 flowAcc_ctrl_2__call.add")
	return a.base + n
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:509:6 ctxCallSC")
	acc := flowAcc_ctrl_2__call{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:518:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

type flowAcc_ctrl_2__generic struct{ base string }

func (a flowAcc_ctrl_2__generic) add(n string) string {rt.P("fixture.go:525:34 flowAcc_ctrl_2__generic.add")
	return a.base + n
}

func ctrl_2__generic() {rt.P("fixture.go:529:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:534:6 ctxGenSC")
	ctxSrc := string(ctxP)
	acc := flowAcc_ctrl_2__generic{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

type flowAcc_ctrl_2__file struct{ base string }

func (a flowAcc_ctrl_2__file) add(n string) string {rt.P("fixture.go:546:31 flowAcc_ctrl_2__file.add")
	return a.base + n
}

func ctrl_2__file() {rt.P("fixture.go:550:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:555:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

type flowAcc_ctrl_2__closure struct{ base string }

func (a flowAcc_ctrl_2__closure) add(n string) string {rt.P("fixture.go:562:34 flowAcc_ctrl_2__closure.add")
	return a.base + n
}

func ctrl_2__closure() {rt.P("fixture.go:566:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:568:11 func-lit")
		acc := flowAcc_ctrl_2__closure{base: "c10"}
		f := acc.add
		acc.base = ctxSrc
		n := "c30"
		r := f(n)
		sinkString(r)
	}
	ctxCl()
}

type flowAcc_ctrl_2__iface struct{ base string }

func (a flowAcc_ctrl_2__iface) add(n string) string {rt.P("fixture.go:581:32 flowAcc_ctrl_2__iface.add")
	return a.base + n
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:589:18 ctxImplSC.Run")
	acc := flowAcc_ctrl_2__iface{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:598:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_2__field struct{ base string }

func (a flowAcc_ctrl_2__field) add(n string) string {rt.P("fixture.go:606:32 flowAcc_ctrl_2__field.add")
	return a.base + n
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:612:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	acc := flowAcc_ctrl_2__field{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

type flowAcc_ctrl_2__elem struct{ base string }

func (a flowAcc_ctrl_2__elem) add(n string) string {rt.P("fixture.go:627:31 flowAcc_ctrl_2__elem.add")
	return a.base + n
}

func ctrl_2__elem() {rt.P("fixture.go:631:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	acc := flowAcc_ctrl_2__elem{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

type flowAcc_ctrl_2__ref struct{ base string }

func (a flowAcc_ctrl_2__ref) add(n string) string {rt.P("fixture.go:645:30 flowAcc_ctrl_2__ref.add")
	return a.base + n
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:649:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:653:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	acc := flowAcc_ctrl_2__ref{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_bound_receiver__call": flow_bound_receiver__call,
	"flow_bound_receiver__generic": flow_bound_receiver__generic,
	"flow_bound_receiver__file": flow_bound_receiver__file,
	"flow_bound_receiver__pkg": flow_bound_receiver__pkg,
	"flow_bound_receiver__closure": flow_bound_receiver__closure,
	"flow_bound_receiver__iface": flow_bound_receiver__iface,
	"flow_bound_receiver__field": flow_bound_receiver__field,
	"flow_bound_receiver__elem": flow_bound_receiver__elem,
	"flow_bound_receiver__ref": flow_bound_receiver__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_bound_receiver_string__call": flow_bound_receiver_string__call,
	"flow_bound_receiver_string__generic": flow_bound_receiver_string__generic,
	"flow_bound_receiver_string__file": flow_bound_receiver_string__file,
	"flow_bound_receiver_string__pkg": flow_bound_receiver_string__pkg,
	"flow_bound_receiver_string__closure": flow_bound_receiver_string__closure,
	"flow_bound_receiver_string__iface": flow_bound_receiver_string__iface,
	"flow_bound_receiver_string__field": flow_bound_receiver_string__field,
	"flow_bound_receiver_string__elem": flow_bound_receiver_string__elem,
	"flow_bound_receiver_string__ref": flow_bound_receiver_string__ref,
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
