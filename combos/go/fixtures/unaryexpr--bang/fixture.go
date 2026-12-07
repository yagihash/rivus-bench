package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallI(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallI")
	x := ctxSrc
	u := 20
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	sink(r)
}

func flow_bang_cond__call() {rt.P("fixture.go:25:6 flow_bang_cond__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_bang_cond__generic() {rt.P("fixture.go:30:6 flow_bang_cond__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:35:6 ctxGenI")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	sink(r)
}

func flow_bang_cond__closure() {rt.P("fixture.go:48:6 flow_bang_cond__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:50:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		ok := x > 0
		r := 0
		if !ok {
			r = 1
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:68:17 ctxImplI.Run")
	x := ctxSrc
	u := 20
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	sink(r)
}

func flow_bang_cond__iface() {rt.P("fixture.go:80:6 flow_bang_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_bang_cond__field() {rt.P("fixture.go:88:6 flow_bang_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	sink(r)
}

func flow_bang_cond__elem() {rt.P("fixture.go:104:6 flow_bang_cond__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:119:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_bang_cond__ref() {rt.P("fixture.go:123:6 flow_bang_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:139:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:151:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:156:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:161:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	sink(r)
}

func ctrl_1__closure() {rt.P("fixture.go:174:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:176:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		ok := x > 0
		r := 0
		if !ok {
			r = 1
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:194:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:206:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:214:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:230:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:245:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:249:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_bang_cond__call": flow_bang_cond__call,
	"flow_bang_cond__generic": flow_bang_cond__generic,
	"flow_bang_cond__closure": flow_bang_cond__closure,
	"flow_bang_cond__iface": flow_bang_cond__iface,
	"flow_bang_cond__field": flow_bang_cond__field,
	"flow_bang_cond__elem": flow_bang_cond__elem,
	"flow_bang_cond__ref": flow_bang_cond__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
