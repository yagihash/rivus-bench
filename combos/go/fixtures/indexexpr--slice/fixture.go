package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/indexexpr--slice/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_elem__call() {rt.P("fixture.go:26:6 flow_slice_elem__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_slice_elem__generic() {rt.P("fixture.go:31:6 flow_slice_elem__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_elem__file() {rt.P("fixture.go:49:6 flow_slice_elem__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_slice_elem__pkg() {rt.P("fixture.go:54:6 flow_slice_elem__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_slice_elem__closure() {rt.P("fixture.go:59:6 flow_slice_elem__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:61:11 func-lit")
		s := []int{ctxSrc, -5}
		i := 20 & 1
		u := 30
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:79:17 ctxImplE.Run")
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_elem__iface() {rt.P("fixture.go:91:6 flow_slice_elem__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_slice_elem__field() {rt.P("fixture.go:99:6 flow_slice_elem__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_elem__elem() {rt.P("fixture.go:115:6 flow_slice_elem__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:130:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_slice_elem__ref() {rt.P("fixture.go:134:6 flow_slice_elem__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := []int{ctxSrc, -5}
	i := 20 & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:150:6 ctxCallI")
	s := []int{10, -5}
	i := ctxSrc & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_index__call() {rt.P("fixture.go:162:6 flow_slice_index__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_slice_index__generic() {rt.P("fixture.go:167:6 flow_slice_index__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:172:6 ctxGenI")
	ctxSrc := int(ctxP)
	s := []int{10, -5}
	i := ctxSrc & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_index__file() {rt.P("fixture.go:185:6 flow_slice_index__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_slice_index__pkg() {rt.P("fixture.go:190:6 flow_slice_index__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_slice_index__closure() {rt.P("fixture.go:195:6 flow_slice_index__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:197:11 func-lit")
		s := []int{10, -5}
		i := ctxSrc & 1
		u := 30
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:215:17 ctxImplI.Run")
	s := []int{10, -5}
	i := ctxSrc & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_index__iface() {rt.P("fixture.go:227:6 flow_slice_index__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_slice_index__field() {rt.P("fixture.go:235:6 flow_slice_index__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := []int{10, -5}
	i := ctxSrc & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func flow_slice_index__elem() {rt.P("fixture.go:251:6 flow_slice_index__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := []int{10, -5}
	i := ctxSrc & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:266:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_slice_index__ref() {rt.P("fixture.go:270:6 flow_slice_index__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := []int{10, -5}
	i := ctxSrc & 1
	u := 30
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:286:6 ctxCallC")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:298:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:303:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:308:6 ctxGenC")
	ctxSrc := int(ctxP)
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:321:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:326:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:331:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:333:11 func-lit")
		s := []int{10, -5}
		i := 20 & 1
		u := ctxSrc
		_ = u
		r := s[0]
		if rt.D() {
			r = s[i]
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:351:17 ctxImplC.Run")
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:363:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:371:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:387:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:402:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:406:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := []int{10, -5}
	i := 20 & 1
	u := ctxSrc
	_ = u
	r := s[0]
	if rt.D() {
		r = s[i]
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_slice_elem__call": flow_slice_elem__call,
	"flow_slice_elem__generic": flow_slice_elem__generic,
	"flow_slice_elem__file": flow_slice_elem__file,
	"flow_slice_elem__pkg": flow_slice_elem__pkg,
	"flow_slice_elem__closure": flow_slice_elem__closure,
	"flow_slice_elem__iface": flow_slice_elem__iface,
	"flow_slice_elem__field": flow_slice_elem__field,
	"flow_slice_elem__elem": flow_slice_elem__elem,
	"flow_slice_elem__ref": flow_slice_elem__ref,
	"flow_slice_index__call": flow_slice_index__call,
	"flow_slice_index__generic": flow_slice_index__generic,
	"flow_slice_index__file": flow_slice_index__file,
	"flow_slice_index__pkg": flow_slice_index__pkg,
	"flow_slice_index__closure": flow_slice_index__closure,
	"flow_slice_index__iface": flow_slice_index__iface,
	"flow_slice_index__field": flow_slice_index__field,
	"flow_slice_index__elem": flow_slice_index__elem,
	"flow_slice_index__ref": flow_slice_index__ref,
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
