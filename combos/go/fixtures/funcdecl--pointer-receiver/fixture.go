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

type flowPtr_flow_receiver_keep_string__call struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__call) set(v string) {rt.P("fixture.go:384:51 flowPtr_flow_receiver_keep_string__call.set")
	c.n = v
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:388:6 ctxCallSE")
	c := flowPtr_flow_receiver_keep_string__call{n: ctxSrc}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

func flow_receiver_keep_string__call() {rt.P("fixture.go:400:6 flow_receiver_keep_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

type flowPtr_flow_receiver_keep_string__generic struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__generic) set(v string) {rt.P("fixture.go:407:54 flowPtr_flow_receiver_keep_string__generic.set")
	c.n = v
}

func flow_receiver_keep_string__generic() {rt.P("fixture.go:411:6 flow_receiver_keep_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:416:6 ctxGenSE")
	ctxSrc := string(ctxP)
	c := flowPtr_flow_receiver_keep_string__generic{n: ctxSrc}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

type flowPtr_flow_receiver_keep_string__file struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__file) set(v string) {rt.P("fixture.go:431:51 flowPtr_flow_receiver_keep_string__file.set")
	c.n = v
}

func flow_receiver_keep_string__file() {rt.P("fixture.go:435:6 flow_receiver_keep_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_receiver_keep_string__pkg() {rt.P("fixture.go:440:6 flow_receiver_keep_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

type flowPtr_flow_receiver_keep_string__closure struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__closure) set(v string) {rt.P("fixture.go:447:54 flowPtr_flow_receiver_keep_string__closure.set")
	c.n = v
}

func flow_receiver_keep_string__closure() {rt.P("fixture.go:451:6 flow_receiver_keep_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:453:11 func-lit")
		c := flowPtr_flow_receiver_keep_string__closure{n: ctxSrc}
		v := "c20"
		u := "c30"
		_ = u
		if rt.D() {
			c.set(v)
		}
		r := c.n
		sinkString(r)
	}
	ctxCl()
}

type flowPtr_flow_receiver_keep_string__iface struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__iface) set(v string) {rt.P("fixture.go:469:52 flowPtr_flow_receiver_keep_string__iface.set")
	c.n = v
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:477:18 ctxImplSE.Run")
	c := flowPtr_flow_receiver_keep_string__iface{n: ctxSrc}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

func flow_receiver_keep_string__iface() {rt.P("fixture.go:489:6 flow_receiver_keep_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type flowPtr_flow_receiver_keep_string__field struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__field) set(v string) {rt.P("fixture.go:497:52 flowPtr_flow_receiver_keep_string__field.set")
	c.n = v
}

type ctxBoxSE struct{ f string }

func flow_receiver_keep_string__field() {rt.P("fixture.go:503:6 flow_receiver_keep_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	c := flowPtr_flow_receiver_keep_string__field{n: ctxSrc}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

type flowPtr_flow_receiver_keep_string__elem struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__elem) set(v string) {rt.P("fixture.go:521:51 flowPtr_flow_receiver_keep_string__elem.set")
	c.n = v
}

func flow_receiver_keep_string__elem() {rt.P("fixture.go:525:6 flow_receiver_keep_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	c := flowPtr_flow_receiver_keep_string__elem{n: ctxSrc}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

type flowPtr_flow_receiver_keep_string__ref struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__ref) set(v string) {rt.P("fixture.go:542:50 flowPtr_flow_receiver_keep_string__ref.set")
	c.n = v
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:546:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_receiver_keep_string__ref() {rt.P("fixture.go:550:6 flow_receiver_keep_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	c := flowPtr_flow_receiver_keep_string__ref{n: ctxSrc}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

type flowPtr_ctrl_2__call struct{ n string }

func (c *flowPtr_ctrl_2__call) set(v string) {rt.P("fixture.go:568:32 flowPtr_ctrl_2__call.set")
	c.n = v
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:572:6 ctxCallSC")
	c := flowPtr_ctrl_2__call{n: "c10"}
	v := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:584:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

type flowPtr_ctrl_2__generic struct{ n string }

func (c *flowPtr_ctrl_2__generic) set(v string) {rt.P("fixture.go:591:35 flowPtr_ctrl_2__generic.set")
	c.n = v
}

func ctrl_2__generic() {rt.P("fixture.go:595:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:600:6 ctxGenSC")
	ctxSrc := string(ctxP)
	c := flowPtr_ctrl_2__generic{n: "c10"}
	v := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

type flowPtr_ctrl_2__file struct{ n string }

func (c *flowPtr_ctrl_2__file) set(v string) {rt.P("fixture.go:615:32 flowPtr_ctrl_2__file.set")
	c.n = v
}

func ctrl_2__file() {rt.P("fixture.go:619:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:624:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

type flowPtr_ctrl_2__closure struct{ n string }

func (c *flowPtr_ctrl_2__closure) set(v string) {rt.P("fixture.go:631:35 flowPtr_ctrl_2__closure.set")
	c.n = v
}

func ctrl_2__closure() {rt.P("fixture.go:635:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:637:11 func-lit")
		c := flowPtr_ctrl_2__closure{n: "c10"}
		v := "c20"
		u := ctxSrc
		_ = u
		if rt.D() {
			c.set(v)
		}
		r := c.n
		sinkString(r)
	}
	ctxCl()
}

type flowPtr_ctrl_2__iface struct{ n string }

func (c *flowPtr_ctrl_2__iface) set(v string) {rt.P("fixture.go:653:33 flowPtr_ctrl_2__iface.set")
	c.n = v
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:661:18 ctxImplSC.Run")
	c := flowPtr_ctrl_2__iface{n: "c10"}
	v := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:673:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type flowPtr_ctrl_2__field struct{ n string }

func (c *flowPtr_ctrl_2__field) set(v string) {rt.P("fixture.go:681:33 flowPtr_ctrl_2__field.set")
	c.n = v
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:687:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	c := flowPtr_ctrl_2__field{n: "c10"}
	v := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

type flowPtr_ctrl_2__elem struct{ n string }

func (c *flowPtr_ctrl_2__elem) set(v string) {rt.P("fixture.go:705:32 flowPtr_ctrl_2__elem.set")
	c.n = v
}

func ctrl_2__elem() {rt.P("fixture.go:709:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	c := flowPtr_ctrl_2__elem{n: "c10"}
	v := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

type flowPtr_ctrl_2__ref struct{ n string }

func (c *flowPtr_ctrl_2__ref) set(v string) {rt.P("fixture.go:726:31 flowPtr_ctrl_2__ref.set")
	c.n = v
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:730:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:734:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	c := flowPtr_ctrl_2__ref{n: "c10"}
	v := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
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
	"flow_receiver_keep_string__call": flow_receiver_keep_string__call,
	"flow_receiver_keep_string__generic": flow_receiver_keep_string__generic,
	"flow_receiver_keep_string__file": flow_receiver_keep_string__file,
	"flow_receiver_keep_string__pkg": flow_receiver_keep_string__pkg,
	"flow_receiver_keep_string__closure": flow_receiver_keep_string__closure,
	"flow_receiver_keep_string__iface": flow_receiver_keep_string__iface,
	"flow_receiver_keep_string__field": flow_receiver_keep_string__field,
	"flow_receiver_keep_string__elem": flow_receiver_keep_string__elem,
	"flow_receiver_keep_string__ref": flow_receiver_keep_string__ref,
	"ctrl_2__call": ctrl_2__call,
	"ctrl_2__generic": ctrl_2__generic,
	"ctrl_2__file": ctrl_2__file,
	"ctrl_2__pkg": ctrl_2__pkg,
	"ctrl_2__closure": ctrl_2__closure,
	"ctrl_2__iface": ctrl_2__iface,
	"ctrl_2__field": ctrl_2__field,
	"ctrl_2__elem": ctrl_2__elem,
	"ctrl_2__ref": ctrl_2__ref,
}
