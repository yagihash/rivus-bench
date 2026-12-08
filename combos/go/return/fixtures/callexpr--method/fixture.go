package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/callexpr--method/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAccflow_method_receiver__call struct{ base int }

func (a flowAccflow_method_receiver__call) add(n int) int {rt.P("fixture.go:16:44 flowAccflow_method_receiver__call.add")
	return a.base + n
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:20:6 ctxCallE")
	acc := flowAccflow_method_receiver__call{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	return r
}

func flow_method_receiver__call() {rt.P("fixture.go:29:6 flow_method_receiver__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowAccflow_method_receiver__generic struct{ base int }

func (a flowAccflow_method_receiver__generic) add(n int) int {rt.P("fixture.go:37:47 flowAccflow_method_receiver__generic.add")
	return a.base + n
}

func flow_method_receiver__generic() {rt.P("fixture.go:41:6 flow_method_receiver__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:47:6 ctxGenE")
	ctxSrc := int(ctxP)
	acc := flowAccflow_method_receiver__generic{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	return r
}

type flowAccflow_method_receiver__file struct{ base int }

func (a flowAccflow_method_receiver__file) add(n int) int {rt.P("fixture.go:59:44 flowAccflow_method_receiver__file.add")
	return a.base + n
}

func flow_method_receiver__file() {rt.P("fixture.go:63:6 flow_method_receiver__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_method_receiver__pkg() {rt.P("fixture.go:69:6 flow_method_receiver__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flowAccflow_method_receiver__closure struct{ base int }

func (a flowAccflow_method_receiver__closure) add(n int) int {rt.P("fixture.go:77:47 flowAccflow_method_receiver__closure.add")
	return a.base + n
}

func flow_method_receiver__closure() {rt.P("fixture.go:81:6 flow_method_receiver__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:83:11 func-lit")
		acc := flowAccflow_method_receiver__closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := acc.add(n)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAccflow_method_receiver__iface struct{ base int }

func (a flowAccflow_method_receiver__iface) add(n int) int {rt.P("fixture.go:97:45 flowAccflow_method_receiver__iface.add")
	return a.base + n
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:105:17 ctxImplE.Run")
	acc := flowAccflow_method_receiver__iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	return r
}

func flow_method_receiver__iface() {rt.P("fixture.go:114:6 flow_method_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAccflow_method_receiver__field struct{ base int }

func (a flowAccflow_method_receiver__field) add(n int) int {rt.P("fixture.go:123:45 flowAccflow_method_receiver__field.add")
	return a.base + n
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:129:22 ctxBoxE.Run")
	acc := flowAccflow_method_receiver__field{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	ctxB.f = r
}

func flow_method_receiver__field() {rt.P("fixture.go:138:6 flow_method_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAccflow_method_receiver__elem struct{ base int }

func (a flowAccflow_method_receiver__elem) add(n int) int {rt.P("fixture.go:148:44 flowAccflow_method_receiver__elem.add")
	return a.base + n
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:152:6 ctxElemE")
	acc := flowAccflow_method_receiver__elem{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	return []int{r}
}

func flow_method_receiver__elem() {rt.P("fixture.go:161:6 flow_method_receiver__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowAccflow_method_receiver__ref struct{ base int }

func (a flowAccflow_method_receiver__ref) add(n int) int {rt.P("fixture.go:170:43 flowAccflow_method_receiver__ref.add")
	return a.base + n
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:174:6 ctxOutE")
	acc := flowAccflow_method_receiver__ref{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	*ctxO = r
}

func flow_method_receiver__ref() {rt.P("fixture.go:183:6 flow_method_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowAccctrl_1__call struct{ base int }

func (a flowAccctrl_1__call) add(n int) int {rt.P("fixture.go:193:30 flowAccctrl_1__call.add")
	return a.base + n
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:197:6 ctxCallC")
	acc := flowAccctrl_1__call{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:206:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowAccctrl_1__generic struct{ base int }

func (a flowAccctrl_1__generic) add(n int) int {rt.P("fixture.go:214:33 flowAccctrl_1__generic.add")
	return a.base + n
}

func ctrl_1__generic() {rt.P("fixture.go:218:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:224:6 ctxGenC")
	ctxSrc := int(ctxP)
	acc := flowAccctrl_1__generic{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	return r
}

type flowAccctrl_1__file struct{ base int }

func (a flowAccctrl_1__file) add(n int) int {rt.P("fixture.go:236:30 flowAccctrl_1__file.add")
	return a.base + n
}

func ctrl_1__file() {rt.P("fixture.go:240:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:246:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type flowAccctrl_1__closure struct{ base int }

func (a flowAccctrl_1__closure) add(n int) int {rt.P("fixture.go:254:33 flowAccctrl_1__closure.add")
	return a.base + n
}

func ctrl_1__closure() {rt.P("fixture.go:258:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:260:11 func-lit")
		acc := flowAccctrl_1__closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := acc.add(n)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAccctrl_1__iface struct{ base int }

func (a flowAccctrl_1__iface) add(n int) int {rt.P("fixture.go:274:31 flowAccctrl_1__iface.add")
	return a.base + n
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:282:17 ctxImplC.Run")
	acc := flowAccctrl_1__iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:291:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAccctrl_1__field struct{ base int }

func (a flowAccctrl_1__field) add(n int) int {rt.P("fixture.go:300:31 flowAccctrl_1__field.add")
	return a.base + n
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:306:22 ctxBoxC.Run")
	acc := flowAccctrl_1__field{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:315:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAccctrl_1__elem struct{ base int }

func (a flowAccctrl_1__elem) add(n int) int {rt.P("fixture.go:325:30 flowAccctrl_1__elem.add")
	return a.base + n
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:329:6 ctxElemC")
	acc := flowAccctrl_1__elem{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:338:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowAccctrl_1__ref struct{ base int }

func (a flowAccctrl_1__ref) add(n int) int {rt.P("fixture.go:347:29 flowAccctrl_1__ref.add")
	return a.base + n
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:351:6 ctxOutC")
	acc := flowAccctrl_1__ref{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := acc.add(n)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:360:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
