package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/funcdecl--value-receiver/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowVal_flow_receiver_copy__call struct{ n int }

func (c flowVal_flow_receiver_copy__call) get() int {rt.P("fixture.go:16:43 flowVal_flow_receiver_copy__call.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__call) bump(d int) int {rt.P("fixture.go:20:43 flowVal_flow_receiver_copy__call.bump")
	c.n += d
	return c.n
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:25:6 ctxCallE")
	c := flowVal_flow_receiver_copy__call{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

func flow_receiver_copy__call() {rt.P("fixture.go:36:6 flow_receiver_copy__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowVal_flow_receiver_copy__generic struct{ n int }

func (c flowVal_flow_receiver_copy__generic) get() int {rt.P("fixture.go:44:46 flowVal_flow_receiver_copy__generic.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__generic) bump(d int) int {rt.P("fixture.go:48:46 flowVal_flow_receiver_copy__generic.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy__generic() {rt.P("fixture.go:53:6 flow_receiver_copy__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:59:6 ctxGenE")
	ctxSrc := int(ctxP)
	c := flowVal_flow_receiver_copy__generic{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

type flowVal_flow_receiver_copy__file struct{ n int }

func (c flowVal_flow_receiver_copy__file) get() int {rt.P("fixture.go:73:43 flowVal_flow_receiver_copy__file.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__file) bump(d int) int {rt.P("fixture.go:77:43 flowVal_flow_receiver_copy__file.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy__file() {rt.P("fixture.go:82:6 flow_receiver_copy__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_receiver_copy__pkg() {rt.P("fixture.go:88:6 flow_receiver_copy__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flowVal_flow_receiver_copy__closure struct{ n int }

func (c flowVal_flow_receiver_copy__closure) get() int {rt.P("fixture.go:96:46 flowVal_flow_receiver_copy__closure.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__closure) bump(d int) int {rt.P("fixture.go:100:46 flowVal_flow_receiver_copy__closure.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy__closure() {rt.P("fixture.go:105:6 flow_receiver_copy__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:107:11 func-lit")
		c := flowVal_flow_receiver_copy__closure{n: ctxSrc}
		d := 20
		r := c.get()
		if rt.D() {
			_ = c.bump(d)
			r = c.n
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowVal_flow_receiver_copy__iface struct{ n int }

func (c flowVal_flow_receiver_copy__iface) get() int {rt.P("fixture.go:123:44 flowVal_flow_receiver_copy__iface.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__iface) bump(d int) int {rt.P("fixture.go:127:44 flowVal_flow_receiver_copy__iface.bump")
	c.n += d
	return c.n
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:136:17 ctxImplE.Run")
	c := flowVal_flow_receiver_copy__iface{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

func flow_receiver_copy__iface() {rt.P("fixture.go:147:6 flow_receiver_copy__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowVal_flow_receiver_copy__field struct{ n int }

func (c flowVal_flow_receiver_copy__field) get() int {rt.P("fixture.go:156:44 flowVal_flow_receiver_copy__field.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__field) bump(d int) int {rt.P("fixture.go:160:44 flowVal_flow_receiver_copy__field.bump")
	c.n += d
	return c.n
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:167:22 ctxBoxE.Run")
	c := flowVal_flow_receiver_copy__field{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	ctxB.f = r
}

func flow_receiver_copy__field() {rt.P("fixture.go:178:6 flow_receiver_copy__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowVal_flow_receiver_copy__elem struct{ n int }

func (c flowVal_flow_receiver_copy__elem) get() int {rt.P("fixture.go:188:43 flowVal_flow_receiver_copy__elem.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__elem) bump(d int) int {rt.P("fixture.go:192:43 flowVal_flow_receiver_copy__elem.bump")
	c.n += d
	return c.n
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:197:6 ctxElemE")
	c := flowVal_flow_receiver_copy__elem{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return []int{r}
}

func flow_receiver_copy__elem() {rt.P("fixture.go:208:6 flow_receiver_copy__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowVal_flow_receiver_copy__ref struct{ n int }

func (c flowVal_flow_receiver_copy__ref) get() int {rt.P("fixture.go:217:42 flowVal_flow_receiver_copy__ref.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__ref) bump(d int) int {rt.P("fixture.go:221:42 flowVal_flow_receiver_copy__ref.bump")
	c.n += d
	return c.n
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:226:6 ctxOutE")
	c := flowVal_flow_receiver_copy__ref{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	*ctxO = r
}

func flow_receiver_copy__ref() {rt.P("fixture.go:237:6 flow_receiver_copy__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowVal_ctrl_1__call struct{ n int }

func (c flowVal_ctrl_1__call) get() int {rt.P("fixture.go:247:31 flowVal_ctrl_1__call.get")
	return c.n
}

func (c flowVal_ctrl_1__call) bump(d int) int {rt.P("fixture.go:251:31 flowVal_ctrl_1__call.bump")
	c.n += d
	return c.n
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:256:6 ctxCallC")
	c := flowVal_ctrl_1__call{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:267:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowVal_ctrl_1__generic struct{ n int }

func (c flowVal_ctrl_1__generic) get() int {rt.P("fixture.go:275:34 flowVal_ctrl_1__generic.get")
	return c.n
}

func (c flowVal_ctrl_1__generic) bump(d int) int {rt.P("fixture.go:279:34 flowVal_ctrl_1__generic.bump")
	c.n += d
	return c.n
}

func ctrl_1__generic() {rt.P("fixture.go:284:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:290:6 ctxGenC")
	ctxSrc := int(ctxP)
	c := flowVal_ctrl_1__generic{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

type flowVal_ctrl_1__file struct{ n int }

func (c flowVal_ctrl_1__file) get() int {rt.P("fixture.go:304:31 flowVal_ctrl_1__file.get")
	return c.n
}

func (c flowVal_ctrl_1__file) bump(d int) int {rt.P("fixture.go:308:31 flowVal_ctrl_1__file.bump")
	c.n += d
	return c.n
}

func ctrl_1__file() {rt.P("fixture.go:313:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:319:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type flowVal_ctrl_1__closure struct{ n int }

func (c flowVal_ctrl_1__closure) get() int {rt.P("fixture.go:327:34 flowVal_ctrl_1__closure.get")
	return c.n
}

func (c flowVal_ctrl_1__closure) bump(d int) int {rt.P("fixture.go:331:34 flowVal_ctrl_1__closure.bump")
	c.n += d
	return c.n
}

func ctrl_1__closure() {rt.P("fixture.go:336:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:338:11 func-lit")
		c := flowVal_ctrl_1__closure{n: 10}
		d := ctxSrc
		r := c.get()
		if rt.D() {
			_ = c.bump(d)
			r = c.n
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowVal_ctrl_1__iface struct{ n int }

func (c flowVal_ctrl_1__iface) get() int {rt.P("fixture.go:354:32 flowVal_ctrl_1__iface.get")
	return c.n
}

func (c flowVal_ctrl_1__iface) bump(d int) int {rt.P("fixture.go:358:32 flowVal_ctrl_1__iface.bump")
	c.n += d
	return c.n
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:367:17 ctxImplC.Run")
	c := flowVal_ctrl_1__iface{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:378:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowVal_ctrl_1__field struct{ n int }

func (c flowVal_ctrl_1__field) get() int {rt.P("fixture.go:387:32 flowVal_ctrl_1__field.get")
	return c.n
}

func (c flowVal_ctrl_1__field) bump(d int) int {rt.P("fixture.go:391:32 flowVal_ctrl_1__field.bump")
	c.n += d
	return c.n
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:398:22 ctxBoxC.Run")
	c := flowVal_ctrl_1__field{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:409:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowVal_ctrl_1__elem struct{ n int }

func (c flowVal_ctrl_1__elem) get() int {rt.P("fixture.go:419:31 flowVal_ctrl_1__elem.get")
	return c.n
}

func (c flowVal_ctrl_1__elem) bump(d int) int {rt.P("fixture.go:423:31 flowVal_ctrl_1__elem.bump")
	c.n += d
	return c.n
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:428:6 ctxElemC")
	c := flowVal_ctrl_1__elem{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:439:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowVal_ctrl_1__ref struct{ n int }

func (c flowVal_ctrl_1__ref) get() int {rt.P("fixture.go:448:30 flowVal_ctrl_1__ref.get")
	return c.n
}

func (c flowVal_ctrl_1__ref) bump(d int) int {rt.P("fixture.go:452:30 flowVal_ctrl_1__ref.bump")
	c.n += d
	return c.n
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:457:6 ctxOutC")
	c := flowVal_ctrl_1__ref{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:468:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_receiver_copy__call": flow_receiver_copy__call,
	"flow_receiver_copy__generic": flow_receiver_copy__generic,
	"flow_receiver_copy__file": flow_receiver_copy__file,
	"flow_receiver_copy__pkg": flow_receiver_copy__pkg,
	"flow_receiver_copy__closure": flow_receiver_copy__closure,
	"flow_receiver_copy__iface": flow_receiver_copy__iface,
	"flow_receiver_copy__field": flow_receiver_copy__field,
	"flow_receiver_copy__elem": flow_receiver_copy__elem,
	"flow_receiver_copy__ref": flow_receiver_copy__ref,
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
