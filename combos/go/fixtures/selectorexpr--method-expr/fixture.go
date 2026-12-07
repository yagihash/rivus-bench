package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/selectorexpr--method-expr/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc_flow_expr_receiver__call struct{ base int }

func (a flowAcc_flow_expr_receiver__call) add(n int) int {rt.P("fixture.go:16:43 flowAcc_flow_expr_receiver__call.add")
	return a.base + n
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:20:6 ctxCallE")
	acc := flowAcc_flow_expr_receiver__call{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__call.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
}

func flow_expr_receiver__call() {rt.P("fixture.go:30:6 flow_expr_receiver__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowAcc_flow_expr_receiver__generic struct{ base int }

func (a flowAcc_flow_expr_receiver__generic) add(n int) int {rt.P("fixture.go:37:46 flowAcc_flow_expr_receiver__generic.add")
	return a.base + n
}

func flow_expr_receiver__generic() {rt.P("fixture.go:41:6 flow_expr_receiver__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:46:6 ctxGenE")
	ctxSrc := int(ctxP)
	acc := flowAcc_flow_expr_receiver__generic{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__generic.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
}

type flowAcc_flow_expr_receiver__file struct{ base int }

func (a flowAcc_flow_expr_receiver__file) add(n int) int {rt.P("fixture.go:59:43 flowAcc_flow_expr_receiver__file.add")
	return a.base + n
}

func flow_expr_receiver__file() {rt.P("fixture.go:63:6 flow_expr_receiver__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_expr_receiver__pkg() {rt.P("fixture.go:68:6 flow_expr_receiver__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flowAcc_flow_expr_receiver__closure struct{ base int }

func (a flowAcc_flow_expr_receiver__closure) add(n int) int {rt.P("fixture.go:75:46 flowAcc_flow_expr_receiver__closure.add")
	return a.base + n
}

func flow_expr_receiver__closure() {rt.P("fixture.go:79:6 flow_expr_receiver__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:81:11 func-lit")
		acc := flowAcc_flow_expr_receiver__closure{base: ctxSrc}
		f := flowAcc_flow_expr_receiver__closure.add
		n := 20
		u := 30
		_ = u
		r := f(acc, n)
		sink(r)
	}
	ctxCl()
}

type flowAcc_flow_expr_receiver__iface struct{ base int }

func (a flowAcc_flow_expr_receiver__iface) add(n int) int {rt.P("fixture.go:95:44 flowAcc_flow_expr_receiver__iface.add")
	return a.base + n
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:103:17 ctxImplE.Run")
	acc := flowAcc_flow_expr_receiver__iface{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__iface.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
}

func flow_expr_receiver__iface() {rt.P("fixture.go:113:6 flow_expr_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowAcc_flow_expr_receiver__field struct{ base int }

func (a flowAcc_flow_expr_receiver__field) add(n int) int {rt.P("fixture.go:121:44 flowAcc_flow_expr_receiver__field.add")
	return a.base + n
}

type ctxBoxE struct{ f int }

func flow_expr_receiver__field() {rt.P("fixture.go:127:6 flow_expr_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	acc := flowAcc_flow_expr_receiver__field{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__field.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
}

type flowAcc_flow_expr_receiver__elem struct{ base int }

func (a flowAcc_flow_expr_receiver__elem) add(n int) int {rt.P("fixture.go:143:43 flowAcc_flow_expr_receiver__elem.add")
	return a.base + n
}

func flow_expr_receiver__elem() {rt.P("fixture.go:147:6 flow_expr_receiver__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	acc := flowAcc_flow_expr_receiver__elem{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__elem.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
}

type flowAcc_flow_expr_receiver__ref struct{ base int }

func (a flowAcc_flow_expr_receiver__ref) add(n int) int {rt.P("fixture.go:162:42 flowAcc_flow_expr_receiver__ref.add")
	return a.base + n
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:166:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_expr_receiver__ref() {rt.P("fixture.go:170:6 flow_expr_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	acc := flowAcc_flow_expr_receiver__ref{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__ref.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
}

type flowAcc_ctrl_1__call struct{ base int }

func (a flowAcc_ctrl_1__call) add(n int) int {rt.P("fixture.go:186:31 flowAcc_ctrl_1__call.add")
	return a.base + n
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:190:6 ctxCallC")
	acc := flowAcc_ctrl_1__call{base: 10}
	f := flowAcc_ctrl_1__call.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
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
	f := flowAcc_ctrl_1__generic.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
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
		f := flowAcc_ctrl_1__closure.add
		n := 20
		u := ctxSrc
		_ = u
		r := f(acc, n)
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
	f := flowAcc_ctrl_1__iface.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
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
	f := flowAcc_ctrl_1__field.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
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
	f := flowAcc_ctrl_1__elem.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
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
	f := flowAcc_ctrl_1__ref.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_expr_receiver__call": flow_expr_receiver__call,
	"flow_expr_receiver__generic": flow_expr_receiver__generic,
	"flow_expr_receiver__file": flow_expr_receiver__file,
	"flow_expr_receiver__pkg": flow_expr_receiver__pkg,
	"flow_expr_receiver__closure": flow_expr_receiver__closure,
	"flow_expr_receiver__iface": flow_expr_receiver__iface,
	"flow_expr_receiver__field": flow_expr_receiver__field,
	"flow_expr_receiver__elem": flow_expr_receiver__elem,
	"flow_expr_receiver__ref": flow_expr_receiver__ref,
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
