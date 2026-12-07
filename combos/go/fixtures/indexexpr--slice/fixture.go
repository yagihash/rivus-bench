package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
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

func flow_slice_elem__call() {rt.P("fixture.go:25:6 flow_slice_elem__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_slice_elem__generic() {rt.P("fixture.go:30:6 flow_slice_elem__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:35:6 ctxGenE")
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

func flow_slice_elem__closure() {rt.P("fixture.go:48:6 flow_slice_elem__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:50:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:68:17 ctxImplE.Run")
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

func flow_slice_elem__iface() {rt.P("fixture.go:80:6 flow_slice_elem__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_slice_elem__field() {rt.P("fixture.go:88:6 flow_slice_elem__field")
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

func flow_slice_elem__elem() {rt.P("fixture.go:104:6 flow_slice_elem__elem")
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

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:119:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_slice_elem__ref() {rt.P("fixture.go:123:6 flow_slice_elem__ref")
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

func ctxCallI(ctxSrc int) {rt.P("fixture.go:139:6 ctxCallI")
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

func flow_slice_index__call() {rt.P("fixture.go:151:6 flow_slice_index__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_slice_index__generic() {rt.P("fixture.go:156:6 flow_slice_index__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:161:6 ctxGenI")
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

func flow_slice_index__closure() {rt.P("fixture.go:174:6 flow_slice_index__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:176:11 func-lit")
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

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:194:17 ctxImplI.Run")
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

func flow_slice_index__iface() {rt.P("fixture.go:206:6 flow_slice_index__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_slice_index__field() {rt.P("fixture.go:214:6 flow_slice_index__field")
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

func flow_slice_index__elem() {rt.P("fixture.go:230:6 flow_slice_index__elem")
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

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:245:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_slice_index__ref() {rt.P("fixture.go:249:6 flow_slice_index__ref")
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:265:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:277:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:282:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:287:6 ctxGenC")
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

func ctrl_1__closure() {rt.P("fixture.go:300:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:302:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:320:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:332:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:340:6 ctrl_1__field")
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

func ctrl_1__elem() {rt.P("fixture.go:356:6 ctrl_1__elem")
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

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:371:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:375:6 ctrl_1__ref")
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
	"flow_slice_elem__closure": flow_slice_elem__closure,
	"flow_slice_elem__iface": flow_slice_elem__iface,
	"flow_slice_elem__field": flow_slice_elem__field,
	"flow_slice_elem__elem": flow_slice_elem__elem,
	"flow_slice_elem__ref": flow_slice_elem__ref,
	"flow_slice_index__call": flow_slice_index__call,
	"flow_slice_index__generic": flow_slice_index__generic,
	"flow_slice_index__closure": flow_slice_index__closure,
	"flow_slice_index__iface": flow_slice_index__iface,
	"flow_slice_index__field": flow_slice_index__field,
	"flow_slice_index__elem": flow_slice_index__elem,
	"flow_slice_index__ref": flow_slice_index__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
