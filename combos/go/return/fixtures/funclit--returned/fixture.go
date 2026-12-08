package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/funclit--returned/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowCounter_flow_returned_capture__call(n int) func() int {rt.P("fixture.go:14:6 flowCounter_flow_returned_capture__call")
	return func() int {rt.P("fixture.go:15:9 func-lit")
		n += 0
		return n
	}
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__call(a)
	r := c()
	return r
}

func flow_returned_capture__call() {rt.P("fixture.go:30:6 flow_returned_capture__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowCounter_flow_returned_capture__generic(n int) func() int {rt.P("fixture.go:36:6 flowCounter_flow_returned_capture__generic")
	return func() int {rt.P("fixture.go:37:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture__generic() {rt.P("fixture.go:43:6 flow_returned_capture__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:49:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__generic(a)
	r := c()
	return r
}

func flowCounter_flow_returned_capture__file(n int) func() int {rt.P("fixture.go:59:6 flowCounter_flow_returned_capture__file")
	return func() int {rt.P("fixture.go:60:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture__file() {rt.P("fixture.go:66:6 flow_returned_capture__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_returned_capture__pkg() {rt.P("fixture.go:72:6 flow_returned_capture__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flowCounter_flow_returned_capture__closure(n int) func() int {rt.P("fixture.go:78:6 flowCounter_flow_returned_capture__closure")
	return func() int {rt.P("fixture.go:79:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture__closure() {rt.P("fixture.go:85:6 flow_returned_capture__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:87:11 func-lit")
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

func flowCounter_flow_returned_capture__iface(n int) func() int {rt.P("fixture.go:99:6 flowCounter_flow_returned_capture__iface")
	return func() int {rt.P("fixture.go:100:9 func-lit")
		n += 0
		return n
	}
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:110:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__iface(a)
	r := c()
	return r
}

func flow_returned_capture__iface() {rt.P("fixture.go:119:6 flow_returned_capture__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowCounter_flow_returned_capture__field(n int) func() int {rt.P("fixture.go:126:6 flowCounter_flow_returned_capture__field")
	return func() int {rt.P("fixture.go:127:9 func-lit")
		n += 0
		return n
	}
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:135:22 ctxBoxE.Run")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__field(a)
	r := c()
	ctxB.f = r
}

func flow_returned_capture__field() {rt.P("fixture.go:144:6 flow_returned_capture__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowCounter_flow_returned_capture__elem(n int) func() int {rt.P("fixture.go:152:6 flowCounter_flow_returned_capture__elem")
	return func() int {rt.P("fixture.go:153:9 func-lit")
		n += 0
		return n
	}
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:159:6 ctxElemE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__elem(a)
	r := c()
	return []int{r}
}

func flow_returned_capture__elem() {rt.P("fixture.go:168:6 flow_returned_capture__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowCounter_flow_returned_capture__ref(n int) func() int {rt.P("fixture.go:175:6 flowCounter_flow_returned_capture__ref")
	return func() int {rt.P("fixture.go:176:9 func-lit")
		n += 0
		return n
	}
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:182:6 ctxOutE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__ref(a)
	r := c()
	*ctxO = r
}

func flow_returned_capture__ref() {rt.P("fixture.go:191:6 flow_returned_capture__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowCounter_ctrl_1__call(n int) func() int {rt.P("fixture.go:199:6 flowCounter_ctrl_1__call")
	return func() int {rt.P("fixture.go:200:9 func-lit")
		n += 0
		return n
	}
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:206:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__call(a)
	r := c()
	return r
}

func ctrl_1__call() {rt.P("fixture.go:215:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowCounter_ctrl_1__generic(n int) func() int {rt.P("fixture.go:221:6 flowCounter_ctrl_1__generic")
	return func() int {rt.P("fixture.go:222:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1__generic() {rt.P("fixture.go:228:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:234:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__generic(a)
	r := c()
	return r
}

func flowCounter_ctrl_1__file(n int) func() int {rt.P("fixture.go:244:6 flowCounter_ctrl_1__file")
	return func() int {rt.P("fixture.go:245:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1__file() {rt.P("fixture.go:251:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:257:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func flowCounter_ctrl_1__closure(n int) func() int {rt.P("fixture.go:263:6 flowCounter_ctrl_1__closure")
	return func() int {rt.P("fixture.go:264:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1__closure() {rt.P("fixture.go:270:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:272:11 func-lit")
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

func flowCounter_ctrl_1__iface(n int) func() int {rt.P("fixture.go:284:6 flowCounter_ctrl_1__iface")
	return func() int {rt.P("fixture.go:285:9 func-lit")
		n += 0
		return n
	}
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:295:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__iface(a)
	r := c()
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:304:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowCounter_ctrl_1__field(n int) func() int {rt.P("fixture.go:311:6 flowCounter_ctrl_1__field")
	return func() int {rt.P("fixture.go:312:9 func-lit")
		n += 0
		return n
	}
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:320:22 ctxBoxC.Run")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__field(a)
	r := c()
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:329:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowCounter_ctrl_1__elem(n int) func() int {rt.P("fixture.go:337:6 flowCounter_ctrl_1__elem")
	return func() int {rt.P("fixture.go:338:9 func-lit")
		n += 0
		return n
	}
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:344:6 ctxElemC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__elem(a)
	r := c()
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:353:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowCounter_ctrl_1__ref(n int) func() int {rt.P("fixture.go:360:6 flowCounter_ctrl_1__ref")
	return func() int {rt.P("fixture.go:361:9 func-lit")
		n += 0
		return n
	}
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:367:6 ctxOutC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__ref(a)
	r := c()
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:376:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_returned_capture__call": flow_returned_capture__call,
	"flow_returned_capture__generic": flow_returned_capture__generic,
	"flow_returned_capture__file": flow_returned_capture__file,
	"flow_returned_capture__pkg": flow_returned_capture__pkg,
	"flow_returned_capture__closure": flow_returned_capture__closure,
	"flow_returned_capture__iface": flow_returned_capture__iface,
	"flow_returned_capture__field": flow_returned_capture__field,
	"flow_returned_capture__elem": flow_returned_capture__elem,
	"flow_returned_capture__ref": flow_returned_capture__ref,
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
