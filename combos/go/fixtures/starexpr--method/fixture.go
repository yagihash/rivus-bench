package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/starexpr--method/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc_flow_method_deref__call struct{ base int }

func (a flowAcc_flow_method_deref__call) add(n int) int {rt.P("fixture.go:16:42 flowAcc_flow_method_deref__call.add")
	return a.base + n
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:20:6 ctxCallE")
	acc := flowAcc_flow_method_deref__call{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	sink(r)
}

func flow_method_deref__call() {rt.P("fixture.go:30:6 flow_method_deref__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowAcc_flow_method_deref__generic struct{ base int }

func (a flowAcc_flow_method_deref__generic) add(n int) int {rt.P("fixture.go:37:45 flowAcc_flow_method_deref__generic.add")
	return a.base + n
}

func flow_method_deref__generic() {rt.P("fixture.go:41:6 flow_method_deref__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:46:6 ctxGenE")
	ctxSrc := int(ctxP)
	acc := flowAcc_flow_method_deref__generic{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	sink(r)
}

type flowAcc_flow_method_deref__file struct{ base int }

func (a flowAcc_flow_method_deref__file) add(n int) int {rt.P("fixture.go:59:42 flowAcc_flow_method_deref__file.add")
	return a.base + n
}

func flow_method_deref__file() {rt.P("fixture.go:63:6 flow_method_deref__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_method_deref__pkg() {rt.P("fixture.go:68:6 flow_method_deref__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flowAcc_flow_method_deref__closure struct{ base int }

func (a flowAcc_flow_method_deref__closure) add(n int) int {rt.P("fixture.go:75:45 flowAcc_flow_method_deref__closure.add")
	return a.base + n
}

func flow_method_deref__closure() {rt.P("fixture.go:79:6 flow_method_deref__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:81:11 func-lit")
		acc := flowAcc_flow_method_deref__closure{base: ctxSrc}
		p := &acc
		n := 20
		u := 30
		_ = u
		r := p.add(n)
		sink(r)
	}
	ctxCl()
}

type flowAcc_flow_method_deref__iface struct{ base int }

func (a flowAcc_flow_method_deref__iface) add(n int) int {rt.P("fixture.go:95:43 flowAcc_flow_method_deref__iface.add")
	return a.base + n
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:103:17 ctxImplE.Run")
	acc := flowAcc_flow_method_deref__iface{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	sink(r)
}

func flow_method_deref__iface() {rt.P("fixture.go:113:6 flow_method_deref__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_method_deref__field struct{ base int }

func (a flowAcc_flow_method_deref__field) add(n int) int {rt.P("fixture.go:121:43 flowAcc_flow_method_deref__field.add")
	return a.base + n
}

type ctxBoxE struct{ f int }

func flow_method_deref__field() {rt.P("fixture.go:127:6 flow_method_deref__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	acc := flowAcc_flow_method_deref__field{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	sink(r)
}

type flowAcc_flow_method_deref__elem struct{ base int }

func (a flowAcc_flow_method_deref__elem) add(n int) int {rt.P("fixture.go:143:42 flowAcc_flow_method_deref__elem.add")
	return a.base + n
}

func flow_method_deref__elem() {rt.P("fixture.go:147:6 flow_method_deref__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	acc := flowAcc_flow_method_deref__elem{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	sink(r)
}

type flowAcc_flow_method_deref__ref struct{ base int }

func (a flowAcc_flow_method_deref__ref) add(n int) int {rt.P("fixture.go:162:41 flowAcc_flow_method_deref__ref.add")
	return a.base + n
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:166:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_method_deref__ref() {rt.P("fixture.go:170:6 flow_method_deref__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	acc := flowAcc_flow_method_deref__ref{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	sink(r)
}

type flowAcc_ctrl_1__call struct{ base int }

func (a flowAcc_ctrl_1__call) add(n int) int {rt.P("fixture.go:186:31 flowAcc_ctrl_1__call.add")
	return a.base + n
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:190:6 ctxCallC")
	acc := flowAcc_ctrl_1__call{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:200:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowAcc_ctrl_1__generic struct{ base int }

func (a flowAcc_ctrl_1__generic) add(n int) int {rt.P("fixture.go:207:34 flowAcc_ctrl_1__generic.add")
	return a.base + n
}

func ctrl_1__generic() {rt.P("fixture.go:211:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:216:6 ctxGenC")
	ctxSrc := int(ctxP)
	acc := flowAcc_ctrl_1__generic{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	sink(r)
}

type flowAcc_ctrl_1__file struct{ base int }

func (a flowAcc_ctrl_1__file) add(n int) int {rt.P("fixture.go:229:31 flowAcc_ctrl_1__file.add")
	return a.base + n
}

func ctrl_1__file() {rt.P("fixture.go:233:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:238:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type flowAcc_ctrl_1__closure struct{ base int }

func (a flowAcc_ctrl_1__closure) add(n int) int {rt.P("fixture.go:245:34 flowAcc_ctrl_1__closure.add")
	return a.base + n
}

func ctrl_1__closure() {rt.P("fixture.go:249:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:251:11 func-lit")
		acc := flowAcc_ctrl_1__closure{base: 10}
		p := &acc
		n := 20
		u := ctxSrc
		_ = u
		r := p.add(n)
		sink(r)
	}
	ctxCl()
}

type flowAcc_ctrl_1__iface struct{ base int }

func (a flowAcc_ctrl_1__iface) add(n int) int {rt.P("fixture.go:265:32 flowAcc_ctrl_1__iface.add")
	return a.base + n
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:273:17 ctxImplC.Run")
	acc := flowAcc_ctrl_1__iface{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:283:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_1__field struct{ base int }

func (a flowAcc_ctrl_1__field) add(n int) int {rt.P("fixture.go:291:32 flowAcc_ctrl_1__field.add")
	return a.base + n
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:297:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	acc := flowAcc_ctrl_1__field{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	sink(r)
}

type flowAcc_ctrl_1__elem struct{ base int }

func (a flowAcc_ctrl_1__elem) add(n int) int {rt.P("fixture.go:313:31 flowAcc_ctrl_1__elem.add")
	return a.base + n
}

func ctrl_1__elem() {rt.P("fixture.go:317:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	acc := flowAcc_ctrl_1__elem{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	sink(r)
}

type flowAcc_ctrl_1__ref struct{ base int }

func (a flowAcc_ctrl_1__ref) add(n int) int {rt.P("fixture.go:332:30 flowAcc_ctrl_1__ref.add")
	return a.base + n
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:336:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:340:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	acc := flowAcc_ctrl_1__ref{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	sink(r)
}

type flowAcc_flow_method_deref_string__call struct{ base string }

func (a flowAcc_flow_method_deref_string__call) add(n string) string {rt.P("fixture.go:356:49 flowAcc_flow_method_deref_string__call.add")
	return a.base + n
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:360:6 ctxCallSE")
	acc := flowAcc_flow_method_deref_string__call{base: ctxSrc}
	p := &acc
	n := "c20"
	u := "c30"
	_ = u
	r := p.add(n)
	sinkString(r)
}

func flow_method_deref_string__call() {rt.P("fixture.go:370:6 flow_method_deref_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

type flowAcc_flow_method_deref_string__generic struct{ base string }

func (a flowAcc_flow_method_deref_string__generic) add(n string) string {rt.P("fixture.go:377:52 flowAcc_flow_method_deref_string__generic.add")
	return a.base + n
}

func flow_method_deref_string__generic() {rt.P("fixture.go:381:6 flow_method_deref_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:386:6 ctxGenSE")
	ctxSrc := string(ctxP)
	acc := flowAcc_flow_method_deref_string__generic{base: ctxSrc}
	p := &acc
	n := "c20"
	u := "c30"
	_ = u
	r := p.add(n)
	sinkString(r)
}

type flowAcc_flow_method_deref_string__file struct{ base string }

func (a flowAcc_flow_method_deref_string__file) add(n string) string {rt.P("fixture.go:399:49 flowAcc_flow_method_deref_string__file.add")
	return a.base + n
}

func flow_method_deref_string__file() {rt.P("fixture.go:403:6 flow_method_deref_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_method_deref_string__pkg() {rt.P("fixture.go:408:6 flow_method_deref_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

type flowAcc_flow_method_deref_string__closure struct{ base string }

func (a flowAcc_flow_method_deref_string__closure) add(n string) string {rt.P("fixture.go:415:52 flowAcc_flow_method_deref_string__closure.add")
	return a.base + n
}

func flow_method_deref_string__closure() {rt.P("fixture.go:419:6 flow_method_deref_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:421:11 func-lit")
		acc := flowAcc_flow_method_deref_string__closure{base: ctxSrc}
		p := &acc
		n := "c20"
		u := "c30"
		_ = u
		r := p.add(n)
		sinkString(r)
	}
	ctxCl()
}

type flowAcc_flow_method_deref_string__iface struct{ base string }

func (a flowAcc_flow_method_deref_string__iface) add(n string) string {rt.P("fixture.go:435:50 flowAcc_flow_method_deref_string__iface.add")
	return a.base + n
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:443:18 ctxImplSE.Run")
	acc := flowAcc_flow_method_deref_string__iface{base: ctxSrc}
	p := &acc
	n := "c20"
	u := "c30"
	_ = u
	r := p.add(n)
	sinkString(r)
}

func flow_method_deref_string__iface() {rt.P("fixture.go:453:6 flow_method_deref_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_method_deref_string__field struct{ base string }

func (a flowAcc_flow_method_deref_string__field) add(n string) string {rt.P("fixture.go:461:50 flowAcc_flow_method_deref_string__field.add")
	return a.base + n
}

type ctxBoxSE struct{ f string }

func flow_method_deref_string__field() {rt.P("fixture.go:467:6 flow_method_deref_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	acc := flowAcc_flow_method_deref_string__field{base: ctxSrc}
	p := &acc
	n := "c20"
	u := "c30"
	_ = u
	r := p.add(n)
	sinkString(r)
}

type flowAcc_flow_method_deref_string__elem struct{ base string }

func (a flowAcc_flow_method_deref_string__elem) add(n string) string {rt.P("fixture.go:483:49 flowAcc_flow_method_deref_string__elem.add")
	return a.base + n
}

func flow_method_deref_string__elem() {rt.P("fixture.go:487:6 flow_method_deref_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	acc := flowAcc_flow_method_deref_string__elem{base: ctxSrc}
	p := &acc
	n := "c20"
	u := "c30"
	_ = u
	r := p.add(n)
	sinkString(r)
}

type flowAcc_flow_method_deref_string__ref struct{ base string }

func (a flowAcc_flow_method_deref_string__ref) add(n string) string {rt.P("fixture.go:502:48 flowAcc_flow_method_deref_string__ref.add")
	return a.base + n
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:506:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_method_deref_string__ref() {rt.P("fixture.go:510:6 flow_method_deref_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	acc := flowAcc_flow_method_deref_string__ref{base: ctxSrc}
	p := &acc
	n := "c20"
	u := "c30"
	_ = u
	r := p.add(n)
	sinkString(r)
}

type flowAcc_ctrl_2__call struct{ base string }

func (a flowAcc_ctrl_2__call) add(n string) string {rt.P("fixture.go:526:31 flowAcc_ctrl_2__call.add")
	return a.base + n
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:530:6 ctxCallSC")
	acc := flowAcc_ctrl_2__call{base: "c10"}
	p := &acc
	n := "c20"
	u := ctxSrc
	_ = u
	r := p.add(n)
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:540:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

type flowAcc_ctrl_2__generic struct{ base string }

func (a flowAcc_ctrl_2__generic) add(n string) string {rt.P("fixture.go:547:34 flowAcc_ctrl_2__generic.add")
	return a.base + n
}

func ctrl_2__generic() {rt.P("fixture.go:551:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:556:6 ctxGenSC")
	ctxSrc := string(ctxP)
	acc := flowAcc_ctrl_2__generic{base: "c10"}
	p := &acc
	n := "c20"
	u := ctxSrc
	_ = u
	r := p.add(n)
	sinkString(r)
}

type flowAcc_ctrl_2__file struct{ base string }

func (a flowAcc_ctrl_2__file) add(n string) string {rt.P("fixture.go:569:31 flowAcc_ctrl_2__file.add")
	return a.base + n
}

func ctrl_2__file() {rt.P("fixture.go:573:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:578:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

type flowAcc_ctrl_2__closure struct{ base string }

func (a flowAcc_ctrl_2__closure) add(n string) string {rt.P("fixture.go:585:34 flowAcc_ctrl_2__closure.add")
	return a.base + n
}

func ctrl_2__closure() {rt.P("fixture.go:589:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:591:11 func-lit")
		acc := flowAcc_ctrl_2__closure{base: "c10"}
		p := &acc
		n := "c20"
		u := ctxSrc
		_ = u
		r := p.add(n)
		sinkString(r)
	}
	ctxCl()
}

type flowAcc_ctrl_2__iface struct{ base string }

func (a flowAcc_ctrl_2__iface) add(n string) string {rt.P("fixture.go:605:32 flowAcc_ctrl_2__iface.add")
	return a.base + n
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:613:18 ctxImplSC.Run")
	acc := flowAcc_ctrl_2__iface{base: "c10"}
	p := &acc
	n := "c20"
	u := ctxSrc
	_ = u
	r := p.add(n)
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:623:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type flowAcc_ctrl_2__field struct{ base string }

func (a flowAcc_ctrl_2__field) add(n string) string {rt.P("fixture.go:631:32 flowAcc_ctrl_2__field.add")
	return a.base + n
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:637:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	acc := flowAcc_ctrl_2__field{base: "c10"}
	p := &acc
	n := "c20"
	u := ctxSrc
	_ = u
	r := p.add(n)
	sinkString(r)
}

type flowAcc_ctrl_2__elem struct{ base string }

func (a flowAcc_ctrl_2__elem) add(n string) string {rt.P("fixture.go:653:31 flowAcc_ctrl_2__elem.add")
	return a.base + n
}

func ctrl_2__elem() {rt.P("fixture.go:657:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	acc := flowAcc_ctrl_2__elem{base: "c10"}
	p := &acc
	n := "c20"
	u := ctxSrc
	_ = u
	r := p.add(n)
	sinkString(r)
}

type flowAcc_ctrl_2__ref struct{ base string }

func (a flowAcc_ctrl_2__ref) add(n string) string {rt.P("fixture.go:672:30 flowAcc_ctrl_2__ref.add")
	return a.base + n
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:676:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:680:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	acc := flowAcc_ctrl_2__ref{base: "c10"}
	p := &acc
	n := "c20"
	u := ctxSrc
	_ = u
	r := p.add(n)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_method_deref__call": flow_method_deref__call,
	"flow_method_deref__generic": flow_method_deref__generic,
	"flow_method_deref__file": flow_method_deref__file,
	"flow_method_deref__pkg": flow_method_deref__pkg,
	"flow_method_deref__closure": flow_method_deref__closure,
	"flow_method_deref__iface": flow_method_deref__iface,
	"flow_method_deref__field": flow_method_deref__field,
	"flow_method_deref__elem": flow_method_deref__elem,
	"flow_method_deref__ref": flow_method_deref__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_method_deref_string__call": flow_method_deref_string__call,
	"flow_method_deref_string__generic": flow_method_deref_string__generic,
	"flow_method_deref_string__file": flow_method_deref_string__file,
	"flow_method_deref_string__pkg": flow_method_deref_string__pkg,
	"flow_method_deref_string__closure": flow_method_deref_string__closure,
	"flow_method_deref_string__iface": flow_method_deref_string__iface,
	"flow_method_deref_string__field": flow_method_deref_string__field,
	"flow_method_deref_string__elem": flow_method_deref_string__elem,
	"flow_method_deref_string__ref": flow_method_deref_string__ref,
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
