package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/sliceexpr--three-index/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func flow_three_keep__call() {rt.P("fixture.go:24:6 flow_three_keep__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_three_keep__generic() {rt.P("fixture.go:29:6 flow_three_keep__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:34:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func flow_three_keep__file() {rt.P("fixture.go:45:6 flow_three_keep__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_three_keep__pkg() {rt.P("fixture.go:50:6 flow_three_keep__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_three_keep__closure() {rt.P("fixture.go:55:6 flow_three_keep__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:57:11 func-lit")
		s := []int{10, ctxSrc}
		t := s[0:1:1]
		c := 30
		t = append(t, c)
		_ = t
		r := s[1]
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:73:17 ctxImplE.Run")
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func flow_three_keep__iface() {rt.P("fixture.go:83:6 flow_three_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_three_keep__field() {rt.P("fixture.go:91:6 flow_three_keep__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func flow_three_keep__elem() {rt.P("fixture.go:105:6 flow_three_keep__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:118:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_three_keep__ref() {rt.P("fixture.go:122:6 flow_three_keep__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:136:6 ctxCallC")
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:146:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:151:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:156:6 ctxGenC")
	ctxSrc := int(ctxP)
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:167:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:172:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:177:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:179:11 func-lit")
		s := []int{10, 20}
		t := s[0:1:1]
		c := ctxSrc
		t = append(t, c)
		_ = t
		r := s[1]
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:195:17 ctxImplC.Run")
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:205:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:213:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:227:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:240:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:244:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_three_keep__call": flow_three_keep__call,
	"flow_three_keep__generic": flow_three_keep__generic,
	"flow_three_keep__file": flow_three_keep__file,
	"flow_three_keep__pkg": flow_three_keep__pkg,
	"flow_three_keep__closure": flow_three_keep__closure,
	"flow_three_keep__iface": flow_three_keep__iface,
	"flow_three_keep__field": flow_three_keep__field,
	"flow_three_keep__elem": flow_three_keep__elem,
	"flow_three_keep__ref": flow_three_keep__ref,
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
