package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func flow_body__call() {rt.P("fixture.go:25:6 flow_body__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_body__generic() {rt.P("fixture.go:30:6 flow_body__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:35:6 ctxGenE")
	ctxSrc := int(ctxP)
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func flow_body__closure() {rt.P("fixture.go:48:6 flow_body__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:50:11 func-lit")
		n := 30 & 3
		r := 20
		a := ctxSrc
		u := 40
		_ = u
		for i := 0; i < n && rt.D(); i++ {
			r = a
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:68:17 ctxImplE.Run")
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func flow_body__iface() {rt.P("fixture.go:80:6 flow_body__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_body__field() {rt.P("fixture.go:88:6 flow_body__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func flow_body__elem() {rt.P("fixture.go:104:6 flow_body__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:119:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_body__ref() {rt.P("fixture.go:123:6 flow_body__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:139:6 ctxCallI")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func flow_count__call() {rt.P("fixture.go:151:6 flow_count__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_count__generic() {rt.P("fixture.go:156:6 flow_count__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:161:6 ctxGenI")
	ctxSrc := int(ctxP)
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func flow_count__closure() {rt.P("fixture.go:174:6 flow_count__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:176:11 func-lit")
		n := ctxSrc & 3
		r := 20
		a := 10
		u := 40
		_ = u
		for i := 0; i < n && rt.D(); i++ {
			r = a
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:194:17 ctxImplI.Run")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func flow_count__iface() {rt.P("fixture.go:206:6 flow_count__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_count__field() {rt.P("fixture.go:214:6 flow_count__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func flow_count__elem() {rt.P("fixture.go:230:6 flow_count__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:245:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_count__ref() {rt.P("fixture.go:249:6 flow_count__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:265:6 ctxCallC")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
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
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func ctrl_1__closure() {rt.P("fixture.go:300:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:302:11 func-lit")
		n := 30 & 3
		r := 20
		a := 10
		u := ctxSrc
		_ = u
		for i := 0; i < n && rt.D(); i++ {
			r = a
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:320:17 ctxImplC.Run")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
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
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:356:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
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
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; i < n && rt.D(); i++ {
		r = a
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_body__call": flow_body__call,
	"flow_body__generic": flow_body__generic,
	"flow_body__closure": flow_body__closure,
	"flow_body__iface": flow_body__iface,
	"flow_body__field": flow_body__field,
	"flow_body__elem": flow_body__elem,
	"flow_body__ref": flow_body__ref,
	"flow_count__call": flow_count__call,
	"flow_count__generic": flow_count__generic,
	"flow_count__closure": flow_count__closure,
	"flow_count__iface": flow_count__iface,
	"flow_count__field": flow_count__field,
	"flow_count__elem": flow_count__elem,
	"flow_count__ref": flow_count__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
