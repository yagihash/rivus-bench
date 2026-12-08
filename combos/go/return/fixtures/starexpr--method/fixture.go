package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc_flow_method_deref__call struct{ base int }

func (a flowAcc_flow_method_deref__call) add(n int) int {rt.P("fixture.go:15:42 flowAcc_flow_method_deref__call.add")
	return a.base + n
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:19:6 ctxCallE")
	acc := flowAcc_flow_method_deref__call{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	return r
}

func flow_method_deref__call() {rt.P("fixture.go:29:6 flow_method_deref__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowAcc_flow_method_deref__generic struct{ base int }

func (a flowAcc_flow_method_deref__generic) add(n int) int {rt.P("fixture.go:37:45 flowAcc_flow_method_deref__generic.add")
	return a.base + n
}

func flow_method_deref__generic() {rt.P("fixture.go:41:6 flow_method_deref__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:47:6 ctxGenE")
	ctxSrc := int(ctxP)
	acc := flowAcc_flow_method_deref__generic{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	return r
}

type flowAcc_flow_method_deref__closure struct{ base int }

func (a flowAcc_flow_method_deref__closure) add(n int) int {rt.P("fixture.go:60:45 flowAcc_flow_method_deref__closure.add")
	return a.base + n
}

func flow_method_deref__closure() {rt.P("fixture.go:64:6 flow_method_deref__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:66:11 func-lit")
		acc := flowAcc_flow_method_deref__closure{base: ctxSrc}
		p := &acc
		n := 20
		u := 30
		_ = u
		r := p.add(n)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_flow_method_deref__iface struct{ base int }

func (a flowAcc_flow_method_deref__iface) add(n int) int {rt.P("fixture.go:81:43 flowAcc_flow_method_deref__iface.add")
	return a.base + n
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:89:17 ctxImplE.Run")
	acc := flowAcc_flow_method_deref__iface{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	return r
}

func flow_method_deref__iface() {rt.P("fixture.go:99:6 flow_method_deref__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_flow_method_deref__field struct{ base int }

func (a flowAcc_flow_method_deref__field) add(n int) int {rt.P("fixture.go:108:43 flowAcc_flow_method_deref__field.add")
	return a.base + n
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:114:22 ctxBoxE.Run")
	acc := flowAcc_flow_method_deref__field{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	ctxB.f = r
}

func flow_method_deref__field() {rt.P("fixture.go:124:6 flow_method_deref__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAcc_flow_method_deref__elem struct{ base int }

func (a flowAcc_flow_method_deref__elem) add(n int) int {rt.P("fixture.go:134:42 flowAcc_flow_method_deref__elem.add")
	return a.base + n
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:138:6 ctxElemE")
	acc := flowAcc_flow_method_deref__elem{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	return []int{r}
}

func flow_method_deref__elem() {rt.P("fixture.go:148:6 flow_method_deref__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowAcc_flow_method_deref__ref struct{ base int }

func (a flowAcc_flow_method_deref__ref) add(n int) int {rt.P("fixture.go:157:41 flowAcc_flow_method_deref__ref.add")
	return a.base + n
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:161:6 ctxOutE")
	acc := flowAcc_flow_method_deref__ref{base: ctxSrc}
	p := &acc
	n := 20
	u := 30
	_ = u
	r := p.add(n)
	*ctxO = r
}

func flow_method_deref__ref() {rt.P("fixture.go:171:6 flow_method_deref__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowAcc_ctrl_1__call struct{ base int }

func (a flowAcc_ctrl_1__call) add(n int) int {rt.P("fixture.go:181:31 flowAcc_ctrl_1__call.add")
	return a.base + n
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:185:6 ctxCallC")
	acc := flowAcc_ctrl_1__call{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:195:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowAcc_ctrl_1__generic struct{ base int }

func (a flowAcc_ctrl_1__generic) add(n int) int {rt.P("fixture.go:203:34 flowAcc_ctrl_1__generic.add")
	return a.base + n
}

func ctrl_1__generic() {rt.P("fixture.go:207:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:213:6 ctxGenC")
	ctxSrc := int(ctxP)
	acc := flowAcc_ctrl_1__generic{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	return r
}

type flowAcc_ctrl_1__closure struct{ base int }

func (a flowAcc_ctrl_1__closure) add(n int) int {rt.P("fixture.go:226:34 flowAcc_ctrl_1__closure.add")
	return a.base + n
}

func ctrl_1__closure() {rt.P("fixture.go:230:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:232:11 func-lit")
		acc := flowAcc_ctrl_1__closure{base: 10}
		p := &acc
		n := 20
		u := ctxSrc
		_ = u
		r := p.add(n)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAcc_ctrl_1__iface struct{ base int }

func (a flowAcc_ctrl_1__iface) add(n int) int {rt.P("fixture.go:247:32 flowAcc_ctrl_1__iface.add")
	return a.base + n
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:255:17 ctxImplC.Run")
	acc := flowAcc_ctrl_1__iface{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:265:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAcc_ctrl_1__field struct{ base int }

func (a flowAcc_ctrl_1__field) add(n int) int {rt.P("fixture.go:274:32 flowAcc_ctrl_1__field.add")
	return a.base + n
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:280:22 ctxBoxC.Run")
	acc := flowAcc_ctrl_1__field{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:290:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAcc_ctrl_1__elem struct{ base int }

func (a flowAcc_ctrl_1__elem) add(n int) int {rt.P("fixture.go:300:31 flowAcc_ctrl_1__elem.add")
	return a.base + n
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:304:6 ctxElemC")
	acc := flowAcc_ctrl_1__elem{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:314:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowAcc_ctrl_1__ref struct{ base int }

func (a flowAcc_ctrl_1__ref) add(n int) int {rt.P("fixture.go:323:30 flowAcc_ctrl_1__ref.add")
	return a.base + n
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:327:6 ctxOutC")
	acc := flowAcc_ctrl_1__ref{base: 10}
	p := &acc
	n := 20
	u := ctxSrc
	_ = u
	r := p.add(n)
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
	"flow_method_deref__call": flow_method_deref__call,
	"flow_method_deref__generic": flow_method_deref__generic,
	"flow_method_deref__closure": flow_method_deref__closure,
	"flow_method_deref__iface": flow_method_deref__iface,
	"flow_method_deref__field": flow_method_deref__field,
	"flow_method_deref__elem": flow_method_deref__elem,
	"flow_method_deref__ref": flow_method_deref__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
