package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallI")
	x := ctxSrc
	u := 20
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	return r
}

func flow_bang_cond__call() {rt.P("fixture.go:25:6 flow_bang_cond__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_bang_cond__generic() {rt.P("fixture.go:31:6 flow_bang_cond__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:37:6 ctxGenI")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	return r
}

func flow_bang_cond__closure() {rt.P("fixture.go:50:6 flow_bang_cond__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:52:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		ok := x > 0
		r := 0
		if !ok {
			r = 1
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:71:17 ctxImplI.Run")
	x := ctxSrc
	u := 20
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	return r
}

func flow_bang_cond__iface() {rt.P("fixture.go:83:6 flow_bang_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:92:22 ctxBoxI.Run")
	x := ctxSrc
	u := 20
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	ctxB.f = r
}

func flow_bang_cond__field() {rt.P("fixture.go:104:6 flow_bang_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:112:6 ctxElemI")
	x := ctxSrc
	u := 20
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	return []int{r}
}

func flow_bang_cond__elem() {rt.P("fixture.go:124:6 flow_bang_cond__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:131:6 ctxOutI")
	x := ctxSrc
	u := 20
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	*ctxO = r
}

func flow_bang_cond__ref() {rt.P("fixture.go:143:6 flow_bang_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:151:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:163:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:169:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:175:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:188:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:190:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		ok := x > 0
		r := 0
		if !ok {
			r = 1
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:209:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:221:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:230:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:242:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:250:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:262:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:269:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	ok := x > 0
	r := 0
	if !ok {
		r = 1
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:281:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
