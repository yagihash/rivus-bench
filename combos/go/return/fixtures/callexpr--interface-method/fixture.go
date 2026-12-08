package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/callexpr--interface-method/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAdderflow_iface_receiver__call interface{ add(n int) int }

type flowImplflow_iface_receiver__call struct{ base int }

func (a flowImplflow_iface_receiver__call) add(n int) int {rt.P("fixture.go:18:44 flowImplflow_iface_receiver__call.add")
	return a.base + n
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:22:6 ctxCallE")
	var s flowAdderflow_iface_receiver__call = flowImplflow_iface_receiver__call{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func flow_iface_receiver__call() {rt.P("fixture.go:31:6 flow_iface_receiver__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowAdderflow_iface_receiver__generic interface{ add(n int) int }

type flowImplflow_iface_receiver__generic struct{ base int }

func (a flowImplflow_iface_receiver__generic) add(n int) int {rt.P("fixture.go:41:47 flowImplflow_iface_receiver__generic.add")
	return a.base + n
}

func flow_iface_receiver__generic() {rt.P("fixture.go:45:6 flow_iface_receiver__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:51:6 ctxGenE")
	ctxSrc := int(ctxP)
	var s flowAdderflow_iface_receiver__generic = flowImplflow_iface_receiver__generic{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

type flowAdderflow_iface_receiver__file interface{ add(n int) int }

type flowImplflow_iface_receiver__file struct{ base int }

func (a flowImplflow_iface_receiver__file) add(n int) int {rt.P("fixture.go:65:44 flowImplflow_iface_receiver__file.add")
	return a.base + n
}

func flow_iface_receiver__file() {rt.P("fixture.go:69:6 flow_iface_receiver__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_iface_receiver__pkg() {rt.P("fixture.go:75:6 flow_iface_receiver__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flowAdderflow_iface_receiver__closure interface{ add(n int) int }

type flowImplflow_iface_receiver__closure struct{ base int }

func (a flowImplflow_iface_receiver__closure) add(n int) int {rt.P("fixture.go:85:47 flowImplflow_iface_receiver__closure.add")
	return a.base + n
}

func flow_iface_receiver__closure() {rt.P("fixture.go:89:6 flow_iface_receiver__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:91:11 func-lit")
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

func (a flowImplflow_iface_receiver__iface) add(n int) int {rt.P("fixture.go:107:45 flowImplflow_iface_receiver__iface.add")
	return a.base + n
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:115:17 ctxImplE.Run")
	var s flowAdderflow_iface_receiver__iface = flowImplflow_iface_receiver__iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func flow_iface_receiver__iface() {rt.P("fixture.go:124:6 flow_iface_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAdderflow_iface_receiver__field interface{ add(n int) int }

type flowImplflow_iface_receiver__field struct{ base int }

func (a flowImplflow_iface_receiver__field) add(n int) int {rt.P("fixture.go:135:45 flowImplflow_iface_receiver__field.add")
	return a.base + n
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:141:22 ctxBoxE.Run")
	var s flowAdderflow_iface_receiver__field = flowImplflow_iface_receiver__field{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	ctxB.f = r
}

func flow_iface_receiver__field() {rt.P("fixture.go:150:6 flow_iface_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAdderflow_iface_receiver__elem interface{ add(n int) int }

type flowImplflow_iface_receiver__elem struct{ base int }

func (a flowImplflow_iface_receiver__elem) add(n int) int {rt.P("fixture.go:162:44 flowImplflow_iface_receiver__elem.add")
	return a.base + n
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:166:6 ctxElemE")
	var s flowAdderflow_iface_receiver__elem = flowImplflow_iface_receiver__elem{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return []int{r}
}

func flow_iface_receiver__elem() {rt.P("fixture.go:175:6 flow_iface_receiver__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowAdderflow_iface_receiver__ref interface{ add(n int) int }

type flowImplflow_iface_receiver__ref struct{ base int }

func (a flowImplflow_iface_receiver__ref) add(n int) int {rt.P("fixture.go:186:43 flowImplflow_iface_receiver__ref.add")
	return a.base + n
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:190:6 ctxOutE")
	var s flowAdderflow_iface_receiver__ref = flowImplflow_iface_receiver__ref{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	*ctxO = r
}

func flow_iface_receiver__ref() {rt.P("fixture.go:199:6 flow_iface_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowAdderctrl_1__call interface{ add(n int) int }

type flowImplctrl_1__call struct{ base int }

func (a flowImplctrl_1__call) add(n int) int {rt.P("fixture.go:211:31 flowImplctrl_1__call.add")
	return a.base + n
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:215:6 ctxCallC")
	var s flowAdderctrl_1__call = flowImplctrl_1__call{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:224:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowAdderctrl_1__generic interface{ add(n int) int }

type flowImplctrl_1__generic struct{ base int }

func (a flowImplctrl_1__generic) add(n int) int {rt.P("fixture.go:234:34 flowImplctrl_1__generic.add")
	return a.base + n
}

func ctrl_1__generic() {rt.P("fixture.go:238:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:244:6 ctxGenC")
	ctxSrc := int(ctxP)
	var s flowAdderctrl_1__generic = flowImplctrl_1__generic{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

type flowAdderctrl_1__file interface{ add(n int) int }

type flowImplctrl_1__file struct{ base int }

func (a flowImplctrl_1__file) add(n int) int {rt.P("fixture.go:258:31 flowImplctrl_1__file.add")
	return a.base + n
}

func ctrl_1__file() {rt.P("fixture.go:262:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:268:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type flowAdderctrl_1__closure interface{ add(n int) int }

type flowImplctrl_1__closure struct{ base int }

func (a flowImplctrl_1__closure) add(n int) int {rt.P("fixture.go:278:34 flowImplctrl_1__closure.add")
	return a.base + n
}

func ctrl_1__closure() {rt.P("fixture.go:282:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:284:11 func-lit")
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

func (a flowImplctrl_1__iface) add(n int) int {rt.P("fixture.go:300:32 flowImplctrl_1__iface.add")
	return a.base + n
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:308:17 ctxImplC.Run")
	var s flowAdderctrl_1__iface = flowImplctrl_1__iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:317:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowAdderctrl_1__field interface{ add(n int) int }

type flowImplctrl_1__field struct{ base int }

func (a flowImplctrl_1__field) add(n int) int {rt.P("fixture.go:328:32 flowImplctrl_1__field.add")
	return a.base + n
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:334:22 ctxBoxC.Run")
	var s flowAdderctrl_1__field = flowImplctrl_1__field{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:343:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowAdderctrl_1__elem interface{ add(n int) int }

type flowImplctrl_1__elem struct{ base int }

func (a flowImplctrl_1__elem) add(n int) int {rt.P("fixture.go:355:31 flowImplctrl_1__elem.add")
	return a.base + n
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:359:6 ctxElemC")
	var s flowAdderctrl_1__elem = flowImplctrl_1__elem{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:368:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowAdderctrl_1__ref interface{ add(n int) int }

type flowImplctrl_1__ref struct{ base int }

func (a flowImplctrl_1__ref) add(n int) int {rt.P("fixture.go:379:30 flowImplctrl_1__ref.add")
	return a.base + n
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:383:6 ctxOutC")
	var s flowAdderctrl_1__ref = flowImplctrl_1__ref{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:392:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_iface_receiver__call": flow_iface_receiver__call,
	"flow_iface_receiver__generic": flow_iface_receiver__generic,
	"flow_iface_receiver__file": flow_iface_receiver__file,
	"flow_iface_receiver__pkg": flow_iface_receiver__pkg,
	"flow_iface_receiver__closure": flow_iface_receiver__closure,
	"flow_iface_receiver__iface": flow_iface_receiver__iface,
	"flow_iface_receiver__field": flow_iface_receiver__field,
	"flow_iface_receiver__elem": flow_iface_receiver__elem,
	"flow_iface_receiver__ref": flow_iface_receiver__ref,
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
