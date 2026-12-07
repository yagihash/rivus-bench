package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/callexpr--method/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAccflow_method_receiver__call struct{ base int }

func (a flowAccflow_method_receiver__call) add(n int) int {rt.P("fixture.go:16:44 flowAccflow_method_receiver__call.add")
	return a.base + n
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:20:6 ctxCallE")
	acc := flowAccflow_method_receiver__call{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

func flow_method_receiver__call() {rt.P("fixture.go:29:6 flow_method_receiver__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowAccflow_method_receiver__generic struct{ base int }

func (a flowAccflow_method_receiver__generic) add(n int) int {rt.P("fixture.go:36:47 flowAccflow_method_receiver__generic.add")
	return a.base + n
}

func flow_method_receiver__generic() {rt.P("fixture.go:40:6 flow_method_receiver__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:45:6 ctxGenE")
	ctxSrc := int(ctxP)
	acc := flowAccflow_method_receiver__generic{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccflow_method_receiver__file struct{ base int }

func (a flowAccflow_method_receiver__file) add(n int) int {rt.P("fixture.go:57:44 flowAccflow_method_receiver__file.add")
	return a.base + n
}

func flow_method_receiver__file() {rt.P("fixture.go:61:6 flow_method_receiver__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_method_receiver__pkg() {rt.P("fixture.go:66:6 flow_method_receiver__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flowAccflow_method_receiver__closure struct{ base int }

func (a flowAccflow_method_receiver__closure) add(n int) int {rt.P("fixture.go:73:47 flowAccflow_method_receiver__closure.add")
	return a.base + n
}

func flow_method_receiver__closure() {rt.P("fixture.go:77:6 flow_method_receiver__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:79:11 func-lit")
		acc := flowAccflow_method_receiver__closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := acc.add(n)
		sink(r)
	}
	ctxCl()
}

type flowAccflow_method_receiver__iface struct{ base int }

func (a flowAccflow_method_receiver__iface) add(n int) int {rt.P("fixture.go:92:45 flowAccflow_method_receiver__iface.add")
	return a.base + n
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:100:17 ctxImplE.Run")
	acc := flowAccflow_method_receiver__iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

func flow_method_receiver__iface() {rt.P("fixture.go:109:6 flow_method_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowAccflow_method_receiver__field struct{ base int }

func (a flowAccflow_method_receiver__field) add(n int) int {rt.P("fixture.go:117:45 flowAccflow_method_receiver__field.add")
	return a.base + n
}

type ctxBoxE struct{ f int }

func flow_method_receiver__field() {rt.P("fixture.go:123:6 flow_method_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	acc := flowAccflow_method_receiver__field{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccflow_method_receiver__elem struct{ base int }

func (a flowAccflow_method_receiver__elem) add(n int) int {rt.P("fixture.go:138:44 flowAccflow_method_receiver__elem.add")
	return a.base + n
}

func flow_method_receiver__elem() {rt.P("fixture.go:142:6 flow_method_receiver__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	acc := flowAccflow_method_receiver__elem{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccflow_method_receiver__ref struct{ base int }

func (a flowAccflow_method_receiver__ref) add(n int) int {rt.P("fixture.go:156:43 flowAccflow_method_receiver__ref.add")
	return a.base + n
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:160:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_method_receiver__ref() {rt.P("fixture.go:164:6 flow_method_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	acc := flowAccflow_method_receiver__ref{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccctrl_1__call struct{ base int }

func (a flowAccctrl_1__call) add(n int) int {rt.P("fixture.go:179:30 flowAccctrl_1__call.add")
	return a.base + n
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:183:6 ctxCallC")
	acc := flowAccctrl_1__call{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:192:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowAccctrl_1__generic struct{ base int }

func (a flowAccctrl_1__generic) add(n int) int {rt.P("fixture.go:199:33 flowAccctrl_1__generic.add")
	return a.base + n
}

func ctrl_1__generic() {rt.P("fixture.go:203:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:208:6 ctxGenC")
	ctxSrc := int(ctxP)
	acc := flowAccctrl_1__generic{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccctrl_1__file struct{ base int }

func (a flowAccctrl_1__file) add(n int) int {rt.P("fixture.go:220:30 flowAccctrl_1__file.add")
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

type flowAccctrl_1__closure struct{ base int }

func (a flowAccctrl_1__closure) add(n int) int {rt.P("fixture.go:236:33 flowAccctrl_1__closure.add")
	return a.base + n
}

func ctrl_1__closure() {rt.P("fixture.go:240:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:242:11 func-lit")
		acc := flowAccctrl_1__closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := acc.add(n)
		sink(r)
	}
	ctxCl()
}

type flowAccctrl_1__iface struct{ base int }

func (a flowAccctrl_1__iface) add(n int) int {rt.P("fixture.go:255:31 flowAccctrl_1__iface.add")
	return a.base + n
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:263:17 ctxImplC.Run")
	acc := flowAccctrl_1__iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:272:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowAccctrl_1__field struct{ base int }

func (a flowAccctrl_1__field) add(n int) int {rt.P("fixture.go:280:31 flowAccctrl_1__field.add")
	return a.base + n
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:286:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	acc := flowAccctrl_1__field{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccctrl_1__elem struct{ base int }

func (a flowAccctrl_1__elem) add(n int) int {rt.P("fixture.go:301:30 flowAccctrl_1__elem.add")
	return a.base + n
}

func ctrl_1__elem() {rt.P("fixture.go:305:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	acc := flowAccctrl_1__elem{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccctrl_1__ref struct{ base int }

func (a flowAccctrl_1__ref) add(n int) int {rt.P("fixture.go:319:29 flowAccctrl_1__ref.add")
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
	acc := flowAccctrl_1__ref{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_method_receiver__call": flow_method_receiver__call,
	"flow_method_receiver__generic": flow_method_receiver__generic,
	"flow_method_receiver__file": flow_method_receiver__file,
	"flow_method_receiver__pkg": flow_method_receiver__pkg,
	"flow_method_receiver__closure": flow_method_receiver__closure,
	"flow_method_receiver__iface": flow_method_receiver__iface,
	"flow_method_receiver__field": flow_method_receiver__field,
	"flow_method_receiver__elem": flow_method_receiver__elem,
	"flow_method_receiver__ref": flow_method_receiver__ref,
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
