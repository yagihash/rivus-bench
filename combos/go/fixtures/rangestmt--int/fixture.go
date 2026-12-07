package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallI(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallI")
	var x int = ctxSrc
	n := x & 3
	u := 20
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func flow_int_count__call() {rt.P("fixture.go:25:6 flow_int_count__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_int_count__generic() {rt.P("fixture.go:30:6 flow_int_count__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:35:6 ctxGenI")
	ctxSrc := int(ctxP)
	var x int = ctxSrc
	n := x & 3
	u := 20
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func flow_int_count__closure() {rt.P("fixture.go:48:6 flow_int_count__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:50:11 func-lit")
		var x int = ctxSrc
		n := x & 3
		u := 20
		_ = u
		r := 0
		for i := range n {
			r += i + 1
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:68:17 ctxImplI.Run")
	var x int = ctxSrc
	n := x & 3
	u := 20
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func flow_int_count__iface() {rt.P("fixture.go:80:6 flow_int_count__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_int_count__field() {rt.P("fixture.go:88:6 flow_int_count__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	var x int = ctxSrc
	n := x & 3
	u := 20
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func flow_int_count__elem() {rt.P("fixture.go:104:6 flow_int_count__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	var x int = ctxSrc
	n := x & 3
	u := 20
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:119:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_int_count__ref() {rt.P("fixture.go:123:6 flow_int_count__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	var x int = ctxSrc
	n := x & 3
	u := 20
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:139:6 ctxCallC")
	var x int = 10
	n := x & 3
	u := ctxSrc
	_ = u
	r := 0
	for i := range n {
		r += i + 1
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
	var x int = 10
	n := x & 3
	u := ctxSrc
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func ctrl_1__closure() {rt.P("fixture.go:174:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:176:11 func-lit")
		var x int = 10
		n := x & 3
		u := ctxSrc
		_ = u
		r := 0
		for i := range n {
			r += i + 1
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:194:17 ctxImplC.Run")
	var x int = 10
	n := x & 3
	u := ctxSrc
	_ = u
	r := 0
	for i := range n {
		r += i + 1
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
	var x int = 10
	n := x & 3
	u := ctxSrc
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:230:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	var x int = 10
	n := x & 3
	u := ctxSrc
	_ = u
	r := 0
	for i := range n {
		r += i + 1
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
	var x int = 10
	n := x & 3
	u := ctxSrc
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_int_count__call": flow_int_count__call,
	"flow_int_count__generic": flow_int_count__generic,
	"flow_int_count__closure": flow_int_count__closure,
	"flow_int_count__iface": flow_int_count__iface,
	"flow_int_count__field": flow_int_count__field,
	"flow_int_count__elem": flow_int_count__elem,
	"flow_int_count__ref": flow_int_count__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
