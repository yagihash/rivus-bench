package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowCounter_flow_returned_capture__call(n int) func() int {rt.P("fixture.go:13:6 flowCounter_flow_returned_capture__call")
	return func() int {rt.P("fixture.go:14:9 func-lit")
		n += 0
		return n
	}
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:20:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__call(a)
	r := c()
	return r
}

func flow_returned_capture__call() {rt.P("fixture.go:29:6 flow_returned_capture__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowCounter_flow_returned_capture__generic(n int) func() int {rt.P("fixture.go:35:6 flowCounter_flow_returned_capture__generic")
	return func() int {rt.P("fixture.go:36:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture__generic() {rt.P("fixture.go:42:6 flow_returned_capture__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:48:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__generic(a)
	r := c()
	return r
}

func flowCounter_flow_returned_capture__closure(n int) func() int {rt.P("fixture.go:58:6 flowCounter_flow_returned_capture__closure")
	return func() int {rt.P("fixture.go:59:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture__closure() {rt.P("fixture.go:65:6 flow_returned_capture__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:67:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		c := flowCounter_flow_returned_capture__closure(a)
		r := c()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowCounter_flow_returned_capture__iface(n int) func() int {rt.P("fixture.go:79:6 flowCounter_flow_returned_capture__iface")
	return func() int {rt.P("fixture.go:80:9 func-lit")
		n += 0
		return n
	}
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:90:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__iface(a)
	r := c()
	return r
}

func flow_returned_capture__iface() {rt.P("fixture.go:99:6 flow_returned_capture__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowCounter_flow_returned_capture__field(n int) func() int {rt.P("fixture.go:106:6 flowCounter_flow_returned_capture__field")
	return func() int {rt.P("fixture.go:107:9 func-lit")
		n += 0
		return n
	}
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:115:22 ctxBoxE.Run")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__field(a)
	r := c()
	ctxB.f = r
}

func flow_returned_capture__field() {rt.P("fixture.go:124:6 flow_returned_capture__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowCounter_flow_returned_capture__elem(n int) func() int {rt.P("fixture.go:132:6 flowCounter_flow_returned_capture__elem")
	return func() int {rt.P("fixture.go:133:9 func-lit")
		n += 0
		return n
	}
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:139:6 ctxElemE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__elem(a)
	r := c()
	return []int{r}
}

func flow_returned_capture__elem() {rt.P("fixture.go:148:6 flow_returned_capture__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowCounter_flow_returned_capture__ref(n int) func() int {rt.P("fixture.go:155:6 flowCounter_flow_returned_capture__ref")
	return func() int {rt.P("fixture.go:156:9 func-lit")
		n += 0
		return n
	}
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:162:6 ctxOutE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__ref(a)
	r := c()
	*ctxO = r
}

func flow_returned_capture__ref() {rt.P("fixture.go:171:6 flow_returned_capture__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowCounter_ctrl_1__call(n int) func() int {rt.P("fixture.go:179:6 flowCounter_ctrl_1__call")
	return func() int {rt.P("fixture.go:180:9 func-lit")
		n += 0
		return n
	}
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:186:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__call(a)
	r := c()
	return r
}

func ctrl_1__call() {rt.P("fixture.go:195:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowCounter_ctrl_1__generic(n int) func() int {rt.P("fixture.go:201:6 flowCounter_ctrl_1__generic")
	return func() int {rt.P("fixture.go:202:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1__generic() {rt.P("fixture.go:208:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:214:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__generic(a)
	r := c()
	return r
}

func flowCounter_ctrl_1__closure(n int) func() int {rt.P("fixture.go:224:6 flowCounter_ctrl_1__closure")
	return func() int {rt.P("fixture.go:225:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1__closure() {rt.P("fixture.go:231:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:233:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		c := flowCounter_ctrl_1__closure(a)
		r := c()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowCounter_ctrl_1__iface(n int) func() int {rt.P("fixture.go:245:6 flowCounter_ctrl_1__iface")
	return func() int {rt.P("fixture.go:246:9 func-lit")
		n += 0
		return n
	}
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:256:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__iface(a)
	r := c()
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:265:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowCounter_ctrl_1__field(n int) func() int {rt.P("fixture.go:272:6 flowCounter_ctrl_1__field")
	return func() int {rt.P("fixture.go:273:9 func-lit")
		n += 0
		return n
	}
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:281:22 ctxBoxC.Run")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__field(a)
	r := c()
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:290:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowCounter_ctrl_1__elem(n int) func() int {rt.P("fixture.go:298:6 flowCounter_ctrl_1__elem")
	return func() int {rt.P("fixture.go:299:9 func-lit")
		n += 0
		return n
	}
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:305:6 ctxElemC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__elem(a)
	r := c()
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:314:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowCounter_ctrl_1__ref(n int) func() int {rt.P("fixture.go:321:6 flowCounter_ctrl_1__ref")
	return func() int {rt.P("fixture.go:322:9 func-lit")
		n += 0
		return n
	}
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:328:6 ctxOutC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__ref(a)
	r := c()
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:337:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_returned_capture__call": flow_returned_capture__call,
	"flow_returned_capture__generic": flow_returned_capture__generic,
	"flow_returned_capture__closure": flow_returned_capture__closure,
	"flow_returned_capture__iface": flow_returned_capture__iface,
	"flow_returned_capture__field": flow_returned_capture__field,
	"flow_returned_capture__elem": flow_returned_capture__elem,
	"flow_returned_capture__ref": flow_returned_capture__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
