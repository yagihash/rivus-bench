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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:19:6 ctxCallE")
	c := flowPtr_flow_receiver_keep__call{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

func flow_receiver_keep__call() {rt.P("fixture.go:31:6 flow_receiver_keep__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowPtr_flow_receiver_keep__generic struct{ n int }

func (c *flowPtr_flow_receiver_keep__generic) set(v int) {rt.P("fixture.go:38:47 flowPtr_flow_receiver_keep__generic.set")
	c.n = v
}

func flow_receiver_keep__generic() {rt.P("fixture.go:42:6 flow_receiver_keep__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:47:6 ctxGenE")
	ctxSrc := int(ctxP)
	c := flowPtr_flow_receiver_keep__generic{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

type flowPtr_flow_receiver_keep__closure struct{ n int }

func (c *flowPtr_flow_receiver_keep__closure) set(v int) {rt.P("fixture.go:62:47 flowPtr_flow_receiver_keep__closure.set")
	c.n = v
}

func flow_receiver_keep__closure() {rt.P("fixture.go:66:6 flow_receiver_keep__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:68:11 func-lit")
		c := flowPtr_flow_receiver_keep__closure{n: ctxSrc}
		v := 20
		u := 30
		_ = u
		if rt.D() {
			c.set(v)
		}
		r := c.n
		sink(r)
	}
	ctxCl()
}

type flowPtr_flow_receiver_keep__iface struct{ n int }

func (c *flowPtr_flow_receiver_keep__iface) set(v int) {rt.P("fixture.go:84:45 flowPtr_flow_receiver_keep__iface.set")
	c.n = v
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:92:17 ctxImplE.Run")
	c := flowPtr_flow_receiver_keep__iface{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

func flow_receiver_keep__iface() {rt.P("fixture.go:104:6 flow_receiver_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowPtr_flow_receiver_keep__field struct{ n int }

func (c *flowPtr_flow_receiver_keep__field) set(v int) {rt.P("fixture.go:112:45 flowPtr_flow_receiver_keep__field.set")
	c.n = v
}

type ctxBoxE struct{ f int }

func flow_receiver_keep__field() {rt.P("fixture.go:118:6 flow_receiver_keep__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	c := flowPtr_flow_receiver_keep__field{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

type flowPtr_flow_receiver_keep__elem struct{ n int }

func (c *flowPtr_flow_receiver_keep__elem) set(v int) {rt.P("fixture.go:136:44 flowPtr_flow_receiver_keep__elem.set")
	c.n = v
}

func flow_receiver_keep__elem() {rt.P("fixture.go:140:6 flow_receiver_keep__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	c := flowPtr_flow_receiver_keep__elem{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

type flowPtr_flow_receiver_keep__ref struct{ n int }

func (c *flowPtr_flow_receiver_keep__ref) set(v int) {rt.P("fixture.go:157:43 flowPtr_flow_receiver_keep__ref.set")
	c.n = v
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:161:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_receiver_keep__ref() {rt.P("fixture.go:165:6 flow_receiver_keep__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	c := flowPtr_flow_receiver_keep__ref{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

type flowPtr_ctrl_1__call struct{ n int }

func (c *flowPtr_ctrl_1__call) set(v int) {rt.P("fixture.go:183:32 flowPtr_ctrl_1__call.set")
	c.n = v
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:187:6 ctxCallC")
	c := flowPtr_ctrl_1__call{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:199:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowPtr_ctrl_1__generic struct{ n int }

func (c *flowPtr_ctrl_1__generic) set(v int) {rt.P("fixture.go:206:35 flowPtr_ctrl_1__generic.set")
	c.n = v
}

func ctrl_1__generic() {rt.P("fixture.go:210:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:215:6 ctxGenC")
	ctxSrc := int(ctxP)
	c := flowPtr_ctrl_1__generic{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

type flowPtr_ctrl_1__closure struct{ n int }

func (c *flowPtr_ctrl_1__closure) set(v int) {rt.P("fixture.go:230:35 flowPtr_ctrl_1__closure.set")
	c.n = v
}

func ctrl_1__closure() {rt.P("fixture.go:234:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:236:11 func-lit")
		c := flowPtr_ctrl_1__closure{n: 10}
		v := 20
		u := ctxSrc
		_ = u
		if rt.D() {
			c.set(v)
		}
		r := c.n
		sink(r)
	}
	ctxCl()
}

type flowPtr_ctrl_1__iface struct{ n int }

func (c *flowPtr_ctrl_1__iface) set(v int) {rt.P("fixture.go:252:33 flowPtr_ctrl_1__iface.set")
	c.n = v
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:260:17 ctxImplC.Run")
	c := flowPtr_ctrl_1__iface{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:272:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowPtr_ctrl_1__field struct{ n int }

func (c *flowPtr_ctrl_1__field) set(v int) {rt.P("fixture.go:280:33 flowPtr_ctrl_1__field.set")
	c.n = v
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:286:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	c := flowPtr_ctrl_1__field{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

type flowPtr_ctrl_1__elem struct{ n int }

func (c *flowPtr_ctrl_1__elem) set(v int) {rt.P("fixture.go:304:32 flowPtr_ctrl_1__elem.set")
	c.n = v
}

func ctrl_1__elem() {rt.P("fixture.go:308:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	c := flowPtr_ctrl_1__elem{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

type flowPtr_ctrl_1__ref struct{ n int }

func (c *flowPtr_ctrl_1__ref) set(v int) {rt.P("fixture.go:325:31 flowPtr_ctrl_1__ref.set")
	c.n = v
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:329:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:333:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	c := flowPtr_ctrl_1__ref{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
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
