package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPtr_flow_receiver_keep__call struct{ n int }

func (c *flowPtr_flow_receiver_keep__call) set(v int) {rt.P("fixture.go:15:44 flowPtr_flow_receiver_keep__call.set")
	c.n = v
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:19:6 ctxCallE")
	c := flowPtr_flow_receiver_keep__call{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	return r
}

func flow_receiver_keep__call() {rt.P("fixture.go:31:6 flow_receiver_keep__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowPtr_flow_receiver_keep__generic struct{ n int }

func (c *flowPtr_flow_receiver_keep__generic) set(v int) {rt.P("fixture.go:39:47 flowPtr_flow_receiver_keep__generic.set")
	c.n = v
}

func flow_receiver_keep__generic() {rt.P("fixture.go:43:6 flow_receiver_keep__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:49:6 ctxGenE")
	ctxSrc := int(ctxP)
	c := flowPtr_flow_receiver_keep__generic{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	return r
}

type flowPtr_flow_receiver_keep__closure struct{ n int }

func (c *flowPtr_flow_receiver_keep__closure) set(v int) {rt.P("fixture.go:64:47 flowPtr_flow_receiver_keep__closure.set")
	c.n = v
}

func flow_receiver_keep__closure() {rt.P("fixture.go:68:6 flow_receiver_keep__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:70:11 func-lit")
		c := flowPtr_flow_receiver_keep__closure{n: ctxSrc}
		v := 20
		u := 30
		_ = u
		if rt.D() {
			c.set(v)
		}
		r := c.n
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPtr_flow_receiver_keep__iface struct{ n int }

func (c *flowPtr_flow_receiver_keep__iface) set(v int) {rt.P("fixture.go:87:45 flowPtr_flow_receiver_keep__iface.set")
	c.n = v
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:95:17 ctxImplE.Run")
	c := flowPtr_flow_receiver_keep__iface{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	return r
}

func flow_receiver_keep__iface() {rt.P("fixture.go:107:6 flow_receiver_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPtr_flow_receiver_keep__field struct{ n int }

func (c *flowPtr_flow_receiver_keep__field) set(v int) {rt.P("fixture.go:116:45 flowPtr_flow_receiver_keep__field.set")
	c.n = v
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:122:22 ctxBoxE.Run")
	c := flowPtr_flow_receiver_keep__field{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	ctxB.f = r
}

func flow_receiver_keep__field() {rt.P("fixture.go:134:6 flow_receiver_keep__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPtr_flow_receiver_keep__elem struct{ n int }

func (c *flowPtr_flow_receiver_keep__elem) set(v int) {rt.P("fixture.go:144:44 flowPtr_flow_receiver_keep__elem.set")
	c.n = v
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:148:6 ctxElemE")
	c := flowPtr_flow_receiver_keep__elem{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	return []int{r}
}

func flow_receiver_keep__elem() {rt.P("fixture.go:160:6 flow_receiver_keep__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowPtr_flow_receiver_keep__ref struct{ n int }

func (c *flowPtr_flow_receiver_keep__ref) set(v int) {rt.P("fixture.go:169:43 flowPtr_flow_receiver_keep__ref.set")
	c.n = v
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:173:6 ctxOutE")
	c := flowPtr_flow_receiver_keep__ref{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	*ctxO = r
}

func flow_receiver_keep__ref() {rt.P("fixture.go:185:6 flow_receiver_keep__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowPtr_ctrl_1__call struct{ n int }

func (c *flowPtr_ctrl_1__call) set(v int) {rt.P("fixture.go:195:32 flowPtr_ctrl_1__call.set")
	c.n = v
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:199:6 ctxCallC")
	c := flowPtr_ctrl_1__call{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	return r
}

func ctrl_1__call() {rt.P("fixture.go:211:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowPtr_ctrl_1__generic struct{ n int }

func (c *flowPtr_ctrl_1__generic) set(v int) {rt.P("fixture.go:219:35 flowPtr_ctrl_1__generic.set")
	c.n = v
}

func ctrl_1__generic() {rt.P("fixture.go:223:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:229:6 ctxGenC")
	ctxSrc := int(ctxP)
	c := flowPtr_ctrl_1__generic{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	return r
}

type flowPtr_ctrl_1__closure struct{ n int }

func (c *flowPtr_ctrl_1__closure) set(v int) {rt.P("fixture.go:244:35 flowPtr_ctrl_1__closure.set")
	c.n = v
}

func ctrl_1__closure() {rt.P("fixture.go:248:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:250:11 func-lit")
		c := flowPtr_ctrl_1__closure{n: 10}
		v := 20
		u := ctxSrc
		_ = u
		if rt.D() {
			c.set(v)
		}
		r := c.n
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPtr_ctrl_1__iface struct{ n int }

func (c *flowPtr_ctrl_1__iface) set(v int) {rt.P("fixture.go:267:33 flowPtr_ctrl_1__iface.set")
	c.n = v
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:275:17 ctxImplC.Run")
	c := flowPtr_ctrl_1__iface{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:287:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPtr_ctrl_1__field struct{ n int }

func (c *flowPtr_ctrl_1__field) set(v int) {rt.P("fixture.go:296:33 flowPtr_ctrl_1__field.set")
	c.n = v
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:302:22 ctxBoxC.Run")
	c := flowPtr_ctrl_1__field{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:314:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPtr_ctrl_1__elem struct{ n int }

func (c *flowPtr_ctrl_1__elem) set(v int) {rt.P("fixture.go:324:32 flowPtr_ctrl_1__elem.set")
	c.n = v
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:328:6 ctxElemC")
	c := flowPtr_ctrl_1__elem{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:340:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowPtr_ctrl_1__ref struct{ n int }

func (c *flowPtr_ctrl_1__ref) set(v int) {rt.P("fixture.go:349:31 flowPtr_ctrl_1__ref.set")
	c.n = v
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:353:6 ctxOutC")
	c := flowPtr_ctrl_1__ref{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:365:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_receiver_keep__call": flow_receiver_keep__call,
	"flow_receiver_keep__generic": flow_receiver_keep__generic,
	"flow_receiver_keep__closure": flow_receiver_keep__closure,
	"flow_receiver_keep__iface": flow_receiver_keep__iface,
	"flow_receiver_keep__field": flow_receiver_keep__field,
	"flow_receiver_keep__elem": flow_receiver_keep__elem,
	"flow_receiver_keep__ref": flow_receiver_keep__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
