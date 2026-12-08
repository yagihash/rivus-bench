package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/funcdecl--pointer-receiver/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPtr_flow_receiver_keep__call struct{ n int }

func (c *flowPtr_flow_receiver_keep__call) set(v int) {rt.P("fixture.go:16:44 flowPtr_flow_receiver_keep__call.set")
	c.n = v
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:20:6 ctxCallE")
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

func flow_receiver_keep__call() {rt.P("fixture.go:32:6 flow_receiver_keep__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowPtr_flow_receiver_keep__generic struct{ n int }

func (c *flowPtr_flow_receiver_keep__generic) set(v int) {rt.P("fixture.go:40:47 flowPtr_flow_receiver_keep__generic.set")
	c.n = v
}

func flow_receiver_keep__generic() {rt.P("fixture.go:44:6 flow_receiver_keep__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:50:6 ctxGenE")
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

type flowPtr_flow_receiver_keep__file struct{ n int }

func (c *flowPtr_flow_receiver_keep__file) set(v int) {rt.P("fixture.go:65:44 flowPtr_flow_receiver_keep__file.set")
	c.n = v
}

func flow_receiver_keep__file() {rt.P("fixture.go:69:6 flow_receiver_keep__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_receiver_keep__pkg() {rt.P("fixture.go:75:6 flow_receiver_keep__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flowPtr_flow_receiver_keep__closure struct{ n int }

func (c *flowPtr_flow_receiver_keep__closure) set(v int) {rt.P("fixture.go:83:47 flowPtr_flow_receiver_keep__closure.set")
	c.n = v
}

func flow_receiver_keep__closure() {rt.P("fixture.go:87:6 flow_receiver_keep__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:89:11 func-lit")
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

func (c *flowPtr_flow_receiver_keep__iface) set(v int) {rt.P("fixture.go:106:45 flowPtr_flow_receiver_keep__iface.set")
	c.n = v
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:114:17 ctxImplE.Run")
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

func flow_receiver_keep__iface() {rt.P("fixture.go:126:6 flow_receiver_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPtr_flow_receiver_keep__field struct{ n int }

func (c *flowPtr_flow_receiver_keep__field) set(v int) {rt.P("fixture.go:135:45 flowPtr_flow_receiver_keep__field.set")
	c.n = v
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:141:22 ctxBoxE.Run")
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

func flow_receiver_keep__field() {rt.P("fixture.go:153:6 flow_receiver_keep__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPtr_flow_receiver_keep__elem struct{ n int }

func (c *flowPtr_flow_receiver_keep__elem) set(v int) {rt.P("fixture.go:163:44 flowPtr_flow_receiver_keep__elem.set")
	c.n = v
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:167:6 ctxElemE")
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

func flow_receiver_keep__elem() {rt.P("fixture.go:179:6 flow_receiver_keep__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowPtr_flow_receiver_keep__ref struct{ n int }

func (c *flowPtr_flow_receiver_keep__ref) set(v int) {rt.P("fixture.go:188:43 flowPtr_flow_receiver_keep__ref.set")
	c.n = v
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:192:6 ctxOutE")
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

func flow_receiver_keep__ref() {rt.P("fixture.go:204:6 flow_receiver_keep__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowPtr_ctrl_1__call struct{ n int }

func (c *flowPtr_ctrl_1__call) set(v int) {rt.P("fixture.go:214:32 flowPtr_ctrl_1__call.set")
	c.n = v
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:218:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:230:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowPtr_ctrl_1__generic struct{ n int }

func (c *flowPtr_ctrl_1__generic) set(v int) {rt.P("fixture.go:238:35 flowPtr_ctrl_1__generic.set")
	c.n = v
}

func ctrl_1__generic() {rt.P("fixture.go:242:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:248:6 ctxGenC")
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

type flowPtr_ctrl_1__file struct{ n int }

func (c *flowPtr_ctrl_1__file) set(v int) {rt.P("fixture.go:263:32 flowPtr_ctrl_1__file.set")
	c.n = v
}

func ctrl_1__file() {rt.P("fixture.go:267:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:273:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type flowPtr_ctrl_1__closure struct{ n int }

func (c *flowPtr_ctrl_1__closure) set(v int) {rt.P("fixture.go:281:35 flowPtr_ctrl_1__closure.set")
	c.n = v
}

func ctrl_1__closure() {rt.P("fixture.go:285:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:287:11 func-lit")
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

func (c *flowPtr_ctrl_1__iface) set(v int) {rt.P("fixture.go:304:33 flowPtr_ctrl_1__iface.set")
	c.n = v
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:312:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:324:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPtr_ctrl_1__field struct{ n int }

func (c *flowPtr_ctrl_1__field) set(v int) {rt.P("fixture.go:333:33 flowPtr_ctrl_1__field.set")
	c.n = v
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:339:22 ctxBoxC.Run")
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

func ctrl_1__field() {rt.P("fixture.go:351:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPtr_ctrl_1__elem struct{ n int }

func (c *flowPtr_ctrl_1__elem) set(v int) {rt.P("fixture.go:361:32 flowPtr_ctrl_1__elem.set")
	c.n = v
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:365:6 ctxElemC")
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

func ctrl_1__elem() {rt.P("fixture.go:377:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowPtr_ctrl_1__ref struct{ n int }

func (c *flowPtr_ctrl_1__ref) set(v int) {rt.P("fixture.go:386:31 flowPtr_ctrl_1__ref.set")
	c.n = v
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:390:6 ctxOutC")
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

func ctrl_1__ref() {rt.P("fixture.go:402:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_receiver_keep__call": flow_receiver_keep__call,
	"flow_receiver_keep__generic": flow_receiver_keep__generic,
	"flow_receiver_keep__file": flow_receiver_keep__file,
	"flow_receiver_keep__pkg": flow_receiver_keep__pkg,
	"flow_receiver_keep__closure": flow_receiver_keep__closure,
	"flow_receiver_keep__iface": flow_receiver_keep__iface,
	"flow_receiver_keep__field": flow_receiver_keep__field,
	"flow_receiver_keep__elem": flow_receiver_keep__elem,
	"flow_receiver_keep__ref": flow_receiver_keep__ref,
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
