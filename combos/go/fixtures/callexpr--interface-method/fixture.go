package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/callexpr--interface-method/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:22:6 ctxCallE")
	var s flowAdderflow_iface_receiver__call = flowImplflow_iface_receiver__call{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func flow_iface_receiver__call() {rt.P("fixture.go:31:6 flow_iface_receiver__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowAdderflow_iface_receiver__generic interface{ add(n int) int }

type flowImplflow_iface_receiver__generic struct{ base int }

func (a flowImplflow_iface_receiver__generic) add(n int) int {rt.P("fixture.go:40:47 flowImplflow_iface_receiver__generic.add")
	return a.base + n
}

func flow_iface_receiver__generic() {rt.P("fixture.go:44:6 flow_iface_receiver__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:49:6 ctxGenE")
	ctxSrc := int(ctxP)
	var s flowAdderflow_iface_receiver__generic = flowImplflow_iface_receiver__generic{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderflow_iface_receiver__file interface{ add(n int) int }

type flowImplflow_iface_receiver__file struct{ base int }

func (a flowImplflow_iface_receiver__file) add(n int) int {rt.P("fixture.go:63:44 flowImplflow_iface_receiver__file.add")
	return a.base + n
}

func flow_iface_receiver__file() {rt.P("fixture.go:67:6 flow_iface_receiver__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_iface_receiver__pkg() {rt.P("fixture.go:72:6 flow_iface_receiver__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flowAdderflow_iface_receiver__closure interface{ add(n int) int }

type flowImplflow_iface_receiver__closure struct{ base int }

func (a flowImplflow_iface_receiver__closure) add(n int) int {rt.P("fixture.go:81:47 flowImplflow_iface_receiver__closure.add")
	return a.base + n
}

func flow_iface_receiver__closure() {rt.P("fixture.go:85:6 flow_iface_receiver__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:87:11 func-lit")
		var s flowAdderflow_iface_receiver__closure = flowImplflow_iface_receiver__closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxCl()
}

type flowAdderflow_iface_receiver__iface interface{ add(n int) int }

type flowImplflow_iface_receiver__iface struct{ base int }

func (a flowImplflow_iface_receiver__iface) add(n int) int {rt.P("fixture.go:102:45 flowImplflow_iface_receiver__iface.add")
	return a.base + n
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:110:17 ctxImplE.Run")
	var s flowAdderflow_iface_receiver__iface = flowImplflow_iface_receiver__iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func flow_iface_receiver__iface() {rt.P("fixture.go:119:6 flow_iface_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowAdderflow_iface_receiver__field interface{ add(n int) int }

type flowImplflow_iface_receiver__field struct{ base int }

func (a flowImplflow_iface_receiver__field) add(n int) int {rt.P("fixture.go:129:45 flowImplflow_iface_receiver__field.add")
	return a.base + n
}

type ctxBoxE struct{ f int }

func flow_iface_receiver__field() {rt.P("fixture.go:135:6 flow_iface_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	var s flowAdderflow_iface_receiver__field = flowImplflow_iface_receiver__field{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderflow_iface_receiver__elem interface{ add(n int) int }

type flowImplflow_iface_receiver__elem struct{ base int }

func (a flowImplflow_iface_receiver__elem) add(n int) int {rt.P("fixture.go:152:44 flowImplflow_iface_receiver__elem.add")
	return a.base + n
}

func flow_iface_receiver__elem() {rt.P("fixture.go:156:6 flow_iface_receiver__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	var s flowAdderflow_iface_receiver__elem = flowImplflow_iface_receiver__elem{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderflow_iface_receiver__ref interface{ add(n int) int }

type flowImplflow_iface_receiver__ref struct{ base int }

func (a flowImplflow_iface_receiver__ref) add(n int) int {rt.P("fixture.go:172:43 flowImplflow_iface_receiver__ref.add")
	return a.base + n
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:176:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_iface_receiver__ref() {rt.P("fixture.go:180:6 flow_iface_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	var s flowAdderflow_iface_receiver__ref = flowImplflow_iface_receiver__ref{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderctrl_1__call interface{ add(n int) int }

type flowImplctrl_1__call struct{ base int }

func (a flowImplctrl_1__call) add(n int) int {rt.P("fixture.go:197:31 flowImplctrl_1__call.add")
	return a.base + n
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:201:6 ctxCallC")
	var s flowAdderctrl_1__call = flowImplctrl_1__call{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:210:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowAdderctrl_1__generic interface{ add(n int) int }

type flowImplctrl_1__generic struct{ base int }

func (a flowImplctrl_1__generic) add(n int) int {rt.P("fixture.go:219:34 flowImplctrl_1__generic.add")
	return a.base + n
}

func ctrl_1__generic() {rt.P("fixture.go:223:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:228:6 ctxGenC")
	ctxSrc := int(ctxP)
	var s flowAdderctrl_1__generic = flowImplctrl_1__generic{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderctrl_1__file interface{ add(n int) int }

type flowImplctrl_1__file struct{ base int }

func (a flowImplctrl_1__file) add(n int) int {rt.P("fixture.go:242:31 flowImplctrl_1__file.add")
	return a.base + n
}

func ctrl_1__file() {rt.P("fixture.go:246:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:251:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type flowAdderctrl_1__closure interface{ add(n int) int }

type flowImplctrl_1__closure struct{ base int }

func (a flowImplctrl_1__closure) add(n int) int {rt.P("fixture.go:260:34 flowImplctrl_1__closure.add")
	return a.base + n
}

func ctrl_1__closure() {rt.P("fixture.go:264:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:266:11 func-lit")
		var s flowAdderctrl_1__closure = flowImplctrl_1__closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxCl()
}

type flowAdderctrl_1__iface interface{ add(n int) int }

type flowImplctrl_1__iface struct{ base int }

func (a flowImplctrl_1__iface) add(n int) int {rt.P("fixture.go:281:32 flowImplctrl_1__iface.add")
	return a.base + n
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:289:17 ctxImplC.Run")
	var s flowAdderctrl_1__iface = flowImplctrl_1__iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:298:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowAdderctrl_1__field interface{ add(n int) int }

type flowImplctrl_1__field struct{ base int }

func (a flowImplctrl_1__field) add(n int) int {rt.P("fixture.go:308:32 flowImplctrl_1__field.add")
	return a.base + n
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:314:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	var s flowAdderctrl_1__field = flowImplctrl_1__field{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderctrl_1__elem interface{ add(n int) int }

type flowImplctrl_1__elem struct{ base int }

func (a flowImplctrl_1__elem) add(n int) int {rt.P("fixture.go:331:31 flowImplctrl_1__elem.add")
	return a.base + n
}

func ctrl_1__elem() {rt.P("fixture.go:335:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	var s flowAdderctrl_1__elem = flowImplctrl_1__elem{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderctrl_1__ref interface{ add(n int) int }

type flowImplctrl_1__ref struct{ base int }

func (a flowImplctrl_1__ref) add(n int) int {rt.P("fixture.go:351:30 flowImplctrl_1__ref.add")
	return a.base + n
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:355:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:359:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	var s flowAdderctrl_1__ref = flowImplctrl_1__ref{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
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
