package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/unaryexpr--bang/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallI(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallI")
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

func flow_bang_cond__call() {rt.P("fixture.go:26:6 flow_bang_cond__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_bang_cond__generic() {rt.P("fixture.go:31:6 flow_bang_cond__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:36:6 ctxGenI")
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

func flow_bang_cond__file() {rt.P("fixture.go:49:6 flow_bang_cond__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_bang_cond__pkg() {rt.P("fixture.go:54:6 flow_bang_cond__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_bang_cond__closure() {rt.P("fixture.go:59:6 flow_bang_cond__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:61:11 func-lit")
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

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:79:17 ctxImplI.Run")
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

func flow_bang_cond__iface() {rt.P("fixture.go:91:6 flow_bang_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_bang_cond__field() {rt.P("fixture.go:99:6 flow_bang_cond__field")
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

func flow_bang_cond__elem() {rt.P("fixture.go:115:6 flow_bang_cond__elem")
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

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:130:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_bang_cond__ref() {rt.P("fixture.go:134:6 flow_bang_cond__ref")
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:150:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:162:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:167:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:172:6 ctxGenC")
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

func ctrl_1__file() {rt.P("fixture.go:185:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:190:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:195:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:197:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:215:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:227:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:235:6 ctrl_1__field")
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

func ctrl_1__elem() {rt.P("fixture.go:251:6 ctrl_1__elem")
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

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:266:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:270:6 ctrl_1__ref")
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
	"flow_bang_cond__file": flow_bang_cond__file,
	"flow_bang_cond__pkg": flow_bang_cond__pkg,
	"flow_bang_cond__closure": flow_bang_cond__closure,
	"flow_bang_cond__iface": flow_bang_cond__iface,
	"flow_bang_cond__field": flow_bang_cond__field,
	"flow_bang_cond__elem": flow_bang_cond__elem,
	"flow_bang_cond__ref": flow_bang_cond__ref,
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
