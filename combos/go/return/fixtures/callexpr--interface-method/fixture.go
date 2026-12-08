package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAdderflow_iface_receiver__call interface{ add(n int) int }

type flowImplflow_iface_receiver__call struct{ base int }

func (a flowImplflow_iface_receiver__call) add(n int) int {rt.P("fixture.go:17:44 flowImplflow_iface_receiver__call.add")
	return a.base + n
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxCallE")
	var s flowAdderflow_iface_receiver__call = flowImplflow_iface_receiver__call{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func flow_iface_receiver__call() {rt.P("fixture.go:30:6 flow_iface_receiver__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowAdderflow_iface_receiver__generic interface{ add(n int) int }

type flowImplflow_iface_receiver__generic struct{ base int }

func (a flowImplflow_iface_receiver__generic) add(n int) int {rt.P("fixture.go:40:47 flowImplflow_iface_receiver__generic.add")
	return a.base + n
}

func flow_iface_receiver__generic() {rt.P("fixture.go:44:6 flow_iface_receiver__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:50:6 ctxGenE")
	ctxSrc := int(ctxP)
	var s flowAdderflow_iface_receiver__generic = flowImplflow_iface_receiver__generic{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

type flowAdderflow_iface_receiver__closure interface{ add(n int) int }

type flowImplflow_iface_receiver__closure struct{ base int }

func (a flowImplflow_iface_receiver__closure) add(n int) int {rt.P("fixture.go:64:47 flowImplflow_iface_receiver__closure.add")
	return a.base + n
}

func flow_iface_receiver__closure() {rt.P("fixture.go:68:6 flow_iface_receiver__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:70:11 func-lit")
		var s flowAdderflow_iface_receiver__closure = flowImplflow_iface_receiver__closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := s.add(n)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAdderflow_iface_receiver__iface interface{ add(n int) int }

type flowImplflow_iface_receiver__iface struct{ base int }

func (a flowImplflow_iface_receiver__iface) add(n int) int {rt.P("fixture.go:86:45 flowImplflow_iface_receiver__iface.add")
	return a.base + n
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:94:17 ctxImplE.Run")
	var s flowAdderflow_iface_receiver__iface = flowImplflow_iface_receiver__iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func flow_iface_receiver__iface() {rt.P("fixture.go:103:6 flow_iface_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAdderflow_iface_receiver__field interface{ add(n int) int }

type flowImplflow_iface_receiver__field struct{ base int }

func (a flowImplflow_iface_receiver__field) add(n int) int {rt.P("fixture.go:114:45 flowImplflow_iface_receiver__field.add")
	return a.base + n
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:120:22 ctxBoxE.Run")
	var s flowAdderflow_iface_receiver__field = flowImplflow_iface_receiver__field{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	ctxB.f = r
}

func flow_iface_receiver__field() {rt.P("fixture.go:129:6 flow_iface_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAdderflow_iface_receiver__elem interface{ add(n int) int }

type flowImplflow_iface_receiver__elem struct{ base int }

func (a flowImplflow_iface_receiver__elem) add(n int) int {rt.P("fixture.go:141:44 flowImplflow_iface_receiver__elem.add")
	return a.base + n
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:145:6 ctxElemE")
	var s flowAdderflow_iface_receiver__elem = flowImplflow_iface_receiver__elem{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return []int{r}
}

func flow_iface_receiver__elem() {rt.P("fixture.go:154:6 flow_iface_receiver__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowAdderflow_iface_receiver__ref interface{ add(n int) int }

type flowImplflow_iface_receiver__ref struct{ base int }

func (a flowImplflow_iface_receiver__ref) add(n int) int {rt.P("fixture.go:165:43 flowImplflow_iface_receiver__ref.add")
	return a.base + n
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:169:6 ctxOutE")
	var s flowAdderflow_iface_receiver__ref = flowImplflow_iface_receiver__ref{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	*ctxO = r
}

func flow_iface_receiver__ref() {rt.P("fixture.go:178:6 flow_iface_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowAdderctrl_1__call interface{ add(n int) int }

type flowImplctrl_1__call struct{ base int }

func (a flowImplctrl_1__call) add(n int) int {rt.P("fixture.go:190:31 flowImplctrl_1__call.add")
	return a.base + n
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:194:6 ctxCallC")
	var s flowAdderctrl_1__call = flowImplctrl_1__call{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:203:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowAdderctrl_1__generic interface{ add(n int) int }

type flowImplctrl_1__generic struct{ base int }

func (a flowImplctrl_1__generic) add(n int) int {rt.P("fixture.go:213:34 flowImplctrl_1__generic.add")
	return a.base + n
}

func ctrl_1__generic() {rt.P("fixture.go:217:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:223:6 ctxGenC")
	ctxSrc := int(ctxP)
	var s flowAdderctrl_1__generic = flowImplctrl_1__generic{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

type flowAdderctrl_1__closure interface{ add(n int) int }

type flowImplctrl_1__closure struct{ base int }

func (a flowImplctrl_1__closure) add(n int) int {rt.P("fixture.go:237:34 flowImplctrl_1__closure.add")
	return a.base + n
}

func ctrl_1__closure() {rt.P("fixture.go:241:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:243:11 func-lit")
		var s flowAdderctrl_1__closure = flowImplctrl_1__closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := s.add(n)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowAdderctrl_1__iface interface{ add(n int) int }

type flowImplctrl_1__iface struct{ base int }

func (a flowImplctrl_1__iface) add(n int) int {rt.P("fixture.go:259:32 flowImplctrl_1__iface.add")
	return a.base + n
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:267:17 ctxImplC.Run")
	var s flowAdderctrl_1__iface = flowImplctrl_1__iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:276:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAdderctrl_1__field interface{ add(n int) int }

type flowImplctrl_1__field struct{ base int }

func (a flowImplctrl_1__field) add(n int) int {rt.P("fixture.go:287:32 flowImplctrl_1__field.add")
	return a.base + n
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:293:22 ctxBoxC.Run")
	var s flowAdderctrl_1__field = flowImplctrl_1__field{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:302:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAdderctrl_1__elem interface{ add(n int) int }

type flowImplctrl_1__elem struct{ base int }

func (a flowImplctrl_1__elem) add(n int) int {rt.P("fixture.go:314:31 flowImplctrl_1__elem.add")
	return a.base + n
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:318:6 ctxElemC")
	var s flowAdderctrl_1__elem = flowImplctrl_1__elem{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:327:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowAdderctrl_1__ref interface{ add(n int) int }

type flowImplctrl_1__ref struct{ base int }

func (a flowImplctrl_1__ref) add(n int) int {rt.P("fixture.go:338:30 flowImplctrl_1__ref.add")
	return a.base + n
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:342:6 ctxOutC")
	var s flowAdderctrl_1__ref = flowImplctrl_1__ref{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:351:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_iface_receiver__call": flow_iface_receiver__call,
	"flow_iface_receiver__generic": flow_iface_receiver__generic,
	"flow_iface_receiver__closure": flow_iface_receiver__closure,
	"flow_iface_receiver__iface": flow_iface_receiver__iface,
	"flow_iface_receiver__field": flow_iface_receiver__field,
	"flow_iface_receiver__elem": flow_iface_receiver__elem,
	"flow_iface_receiver__ref": flow_iface_receiver__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
