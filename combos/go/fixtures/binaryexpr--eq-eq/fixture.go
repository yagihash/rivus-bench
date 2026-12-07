package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowKeyint(v int) int {rt.P("fixture.go:13:6 flowKeyint")
	return v & 1
}

func flowKeystring(v string) string {rt.P("fixture.go:17:6 flowKeystring")
	n := len(v) - 1
	return v[n:]
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:22:6 ctxCallI")
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
}

func flow_left__call() {rt.P("fixture.go:36:6 flow_left__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_left__generic() {rt.P("fixture.go:41:6 flow_left__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:46:6 ctxGenI")
	ctxSrc := int(ctxP)
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
}

func flow_left__closure() {rt.P("fixture.go:61:6 flow_left__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:63:11 func-lit")
		x0 := ctxSrc
		y0 := 20
		x := flowKeyint(x0)
		y := flowKeyint(y0)
		u := 30
		_ = u
		r := 0
		if x == y {
			r = 1
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:83:17 ctxImplI.Run")
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
}

func flow_left__iface() {rt.P("fixture.go:97:6 flow_left__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_left__field() {rt.P("fixture.go:105:6 flow_left__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
}

func flow_left__elem() {rt.P("fixture.go:123:6 flow_left__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:140:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_left__ref() {rt.P("fixture.go:144:6 flow_left__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:162:6 ctxCallC")
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:176:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:181:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:186:6 ctxGenC")
	ctxSrc := int(ctxP)
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
}

func ctrl_1__closure() {rt.P("fixture.go:201:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:203:11 func-lit")
		x0 := 10
		y0 := 20
		x := flowKeyint(x0)
		y := flowKeyint(y0)
		u := ctxSrc
		_ = u
		r := 0
		if x == y {
			r = 1
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:223:17 ctxImplC.Run")
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:237:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:245:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:263:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:280:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:284:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x == y {
		r = 1
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_left__call": flow_left__call,
	"flow_left__generic": flow_left__generic,
	"flow_left__closure": flow_left__closure,
	"flow_left__iface": flow_left__iface,
	"flow_left__field": flow_left__field,
	"flow_left__elem": flow_left__elem,
	"flow_left__ref": flow_left__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
