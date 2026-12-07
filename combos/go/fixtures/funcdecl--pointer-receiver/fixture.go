package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/funcdecl--pointer-receiver/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPtr_flow_receiver_keep__call struct{ n int }

func (c *flowPtr_flow_receiver_keep__call) set(v int) {rt.P("fixture.go:16:44 flowPtr_flow_receiver_keep__call.set")
	c.n = v
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:20:6 ctxCallE")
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

func flow_receiver_keep__call() {rt.P("fixture.go:32:6 flow_receiver_keep__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowPtr_flow_receiver_keep__generic struct{ n int }

func (c *flowPtr_flow_receiver_keep__generic) set(v int) {rt.P("fixture.go:39:47 flowPtr_flow_receiver_keep__generic.set")
	c.n = v
}

func flow_receiver_keep__generic() {rt.P("fixture.go:43:6 flow_receiver_keep__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:48:6 ctxGenE")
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

type flowPtr_flow_receiver_keep__file struct{ n int }

func (c *flowPtr_flow_receiver_keep__file) set(v int) {rt.P("fixture.go:63:44 flowPtr_flow_receiver_keep__file.set")
	c.n = v
}

func flow_receiver_keep__file() {rt.P("fixture.go:67:6 flow_receiver_keep__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_receiver_keep__pkg() {rt.P("fixture.go:72:6 flow_receiver_keep__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flowPtr_flow_receiver_keep__closure struct{ n int }

func (c *flowPtr_flow_receiver_keep__closure) set(v int) {rt.P("fixture.go:79:47 flowPtr_flow_receiver_keep__closure.set")
	c.n = v
}

func flow_receiver_keep__closure() {rt.P("fixture.go:83:6 flow_receiver_keep__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:85:11 func-lit")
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

func (c *flowPtr_flow_receiver_keep__iface) set(v int) {rt.P("fixture.go:101:45 flowPtr_flow_receiver_keep__iface.set")
	c.n = v
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:109:17 ctxImplE.Run")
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

func flow_receiver_keep__iface() {rt.P("fixture.go:121:6 flow_receiver_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowPtr_flow_receiver_keep__field struct{ n int }

func (c *flowPtr_flow_receiver_keep__field) set(v int) {rt.P("fixture.go:129:45 flowPtr_flow_receiver_keep__field.set")
	c.n = v
}

type ctxBoxE struct{ f int }

func flow_receiver_keep__field() {rt.P("fixture.go:135:6 flow_receiver_keep__field")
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

func (c *flowPtr_flow_receiver_keep__elem) set(v int) {rt.P("fixture.go:153:44 flowPtr_flow_receiver_keep__elem.set")
	c.n = v
}

func flow_receiver_keep__elem() {rt.P("fixture.go:157:6 flow_receiver_keep__elem")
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

func (c *flowPtr_flow_receiver_keep__ref) set(v int) {rt.P("fixture.go:174:43 flowPtr_flow_receiver_keep__ref.set")
	c.n = v
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:178:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_receiver_keep__ref() {rt.P("fixture.go:182:6 flow_receiver_keep__ref")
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

func (c *flowPtr_ctrl_1__call) set(v int) {rt.P("fixture.go:200:32 flowPtr_ctrl_1__call.set")
	c.n = v
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:204:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:216:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowPtr_ctrl_1__generic struct{ n int }

func (c *flowPtr_ctrl_1__generic) set(v int) {rt.P("fixture.go:223:35 flowPtr_ctrl_1__generic.set")
	c.n = v
}

func ctrl_1__generic() {rt.P("fixture.go:227:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:232:6 ctxGenC")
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

type flowPtr_ctrl_1__file struct{ n int }

func (c *flowPtr_ctrl_1__file) set(v int) {rt.P("fixture.go:247:32 flowPtr_ctrl_1__file.set")
	c.n = v
}

func ctrl_1__file() {rt.P("fixture.go:251:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:256:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type flowPtr_ctrl_1__closure struct{ n int }

func (c *flowPtr_ctrl_1__closure) set(v int) {rt.P("fixture.go:263:35 flowPtr_ctrl_1__closure.set")
	c.n = v
}

func ctrl_1__closure() {rt.P("fixture.go:267:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:269:11 func-lit")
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

func (c *flowPtr_ctrl_1__iface) set(v int) {rt.P("fixture.go:285:33 flowPtr_ctrl_1__iface.set")
	c.n = v
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:293:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:305:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowPtr_ctrl_1__field struct{ n int }

func (c *flowPtr_ctrl_1__field) set(v int) {rt.P("fixture.go:313:33 flowPtr_ctrl_1__field.set")
	c.n = v
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:319:6 ctrl_1__field")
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

func (c *flowPtr_ctrl_1__elem) set(v int) {rt.P("fixture.go:337:32 flowPtr_ctrl_1__elem.set")
	c.n = v
}

func ctrl_1__elem() {rt.P("fixture.go:341:6 ctrl_1__elem")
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

func (c *flowPtr_ctrl_1__ref) set(v int) {rt.P("fixture.go:358:31 flowPtr_ctrl_1__ref.set")
	c.n = v
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:362:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:366:6 ctrl_1__ref")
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
