package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowVal_flow_receiver_copy__call struct{ n int }

func (c flowVal_flow_receiver_copy__call) get() int {rt.P("fixture.go:15:43 flowVal_flow_receiver_copy__call.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__call) bump(d int) int {rt.P("fixture.go:19:43 flowVal_flow_receiver_copy__call.bump")
	c.n += d
	return c.n
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:24:6 ctxCallE")
	c := flowVal_flow_receiver_copy__call{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func flow_receiver_copy__call() {rt.P("fixture.go:35:6 flow_receiver_copy__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowVal_flow_receiver_copy__generic struct{ n int }

func (c flowVal_flow_receiver_copy__generic) get() int {rt.P("fixture.go:42:46 flowVal_flow_receiver_copy__generic.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__generic) bump(d int) int {rt.P("fixture.go:46:46 flowVal_flow_receiver_copy__generic.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy__generic() {rt.P("fixture.go:51:6 flow_receiver_copy__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:56:6 ctxGenE")
	ctxSrc := int(ctxP)
	c := flowVal_flow_receiver_copy__generic{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_flow_receiver_copy__closure struct{ n int }

func (c flowVal_flow_receiver_copy__closure) get() int {rt.P("fixture.go:70:46 flowVal_flow_receiver_copy__closure.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__closure) bump(d int) int {rt.P("fixture.go:74:46 flowVal_flow_receiver_copy__closure.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy__closure() {rt.P("fixture.go:79:6 flow_receiver_copy__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:81:11 func-lit")
		c := flowVal_flow_receiver_copy__closure{n: ctxSrc}
		d := 20
		r := c.get()
		if rt.D() {
			_ = c.bump(d)
			r = c.n
		}
		sink(r)
	}
	ctxCl()
}

type flowVal_flow_receiver_copy__iface struct{ n int }

func (c flowVal_flow_receiver_copy__iface) get() int {rt.P("fixture.go:96:44 flowVal_flow_receiver_copy__iface.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__iface) bump(d int) int {rt.P("fixture.go:100:44 flowVal_flow_receiver_copy__iface.bump")
	c.n += d
	return c.n
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:109:17 ctxImplE.Run")
	c := flowVal_flow_receiver_copy__iface{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func flow_receiver_copy__iface() {rt.P("fixture.go:120:6 flow_receiver_copy__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowVal_flow_receiver_copy__field struct{ n int }

func (c flowVal_flow_receiver_copy__field) get() int {rt.P("fixture.go:128:44 flowVal_flow_receiver_copy__field.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__field) bump(d int) int {rt.P("fixture.go:132:44 flowVal_flow_receiver_copy__field.bump")
	c.n += d
	return c.n
}

type ctxBoxE struct{ f int }

func flow_receiver_copy__field() {rt.P("fixture.go:139:6 flow_receiver_copy__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	c := flowVal_flow_receiver_copy__field{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_flow_receiver_copy__elem struct{ n int }

func (c flowVal_flow_receiver_copy__elem) get() int {rt.P("fixture.go:156:43 flowVal_flow_receiver_copy__elem.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__elem) bump(d int) int {rt.P("fixture.go:160:43 flowVal_flow_receiver_copy__elem.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy__elem() {rt.P("fixture.go:165:6 flow_receiver_copy__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	c := flowVal_flow_receiver_copy__elem{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_flow_receiver_copy__ref struct{ n int }

func (c flowVal_flow_receiver_copy__ref) get() int {rt.P("fixture.go:181:42 flowVal_flow_receiver_copy__ref.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__ref) bump(d int) int {rt.P("fixture.go:185:42 flowVal_flow_receiver_copy__ref.bump")
	c.n += d
	return c.n
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:190:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_receiver_copy__ref() {rt.P("fixture.go:194:6 flow_receiver_copy__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	c := flowVal_flow_receiver_copy__ref{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_ctrl_1__call struct{ n int }

func (c flowVal_ctrl_1__call) get() int {rt.P("fixture.go:211:31 flowVal_ctrl_1__call.get")
	return c.n
}

func (c flowVal_ctrl_1__call) bump(d int) int {rt.P("fixture.go:215:31 flowVal_ctrl_1__call.bump")
	c.n += d
	return c.n
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:220:6 ctxCallC")
	c := flowVal_ctrl_1__call{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:231:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowVal_ctrl_1__generic struct{ n int }

func (c flowVal_ctrl_1__generic) get() int {rt.P("fixture.go:238:34 flowVal_ctrl_1__generic.get")
	return c.n
}

func (c flowVal_ctrl_1__generic) bump(d int) int {rt.P("fixture.go:242:34 flowVal_ctrl_1__generic.bump")
	c.n += d
	return c.n
}

func ctrl_1__generic() {rt.P("fixture.go:247:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:252:6 ctxGenC")
	ctxSrc := int(ctxP)
	c := flowVal_ctrl_1__generic{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_ctrl_1__closure struct{ n int }

func (c flowVal_ctrl_1__closure) get() int {rt.P("fixture.go:266:34 flowVal_ctrl_1__closure.get")
	return c.n
}

func (c flowVal_ctrl_1__closure) bump(d int) int {rt.P("fixture.go:270:34 flowVal_ctrl_1__closure.bump")
	c.n += d
	return c.n
}

func ctrl_1__closure() {rt.P("fixture.go:275:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:277:11 func-lit")
		c := flowVal_ctrl_1__closure{n: 10}
		d := ctxSrc
		r := c.get()
		if rt.D() {
			_ = c.bump(d)
			r = c.n
		}
		sink(r)
	}
	ctxCl()
}

type flowVal_ctrl_1__iface struct{ n int }

func (c flowVal_ctrl_1__iface) get() int {rt.P("fixture.go:292:32 flowVal_ctrl_1__iface.get")
	return c.n
}

func (c flowVal_ctrl_1__iface) bump(d int) int {rt.P("fixture.go:296:32 flowVal_ctrl_1__iface.bump")
	c.n += d
	return c.n
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:305:17 ctxImplC.Run")
	c := flowVal_ctrl_1__iface{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:316:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowVal_ctrl_1__field struct{ n int }

func (c flowVal_ctrl_1__field) get() int {rt.P("fixture.go:324:32 flowVal_ctrl_1__field.get")
	return c.n
}

func (c flowVal_ctrl_1__field) bump(d int) int {rt.P("fixture.go:328:32 flowVal_ctrl_1__field.bump")
	c.n += d
	return c.n
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:335:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	c := flowVal_ctrl_1__field{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_ctrl_1__elem struct{ n int }

func (c flowVal_ctrl_1__elem) get() int {rt.P("fixture.go:352:31 flowVal_ctrl_1__elem.get")
	return c.n
}

func (c flowVal_ctrl_1__elem) bump(d int) int {rt.P("fixture.go:356:31 flowVal_ctrl_1__elem.bump")
	c.n += d
	return c.n
}

func ctrl_1__elem() {rt.P("fixture.go:361:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	c := flowVal_ctrl_1__elem{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

type flowVal_ctrl_1__ref struct{ n int }

func (c flowVal_ctrl_1__ref) get() int {rt.P("fixture.go:377:30 flowVal_ctrl_1__ref.get")
	return c.n
}

func (c flowVal_ctrl_1__ref) bump(d int) int {rt.P("fixture.go:381:30 flowVal_ctrl_1__ref.bump")
	c.n += d
	return c.n
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:386:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:390:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	c := flowVal_ctrl_1__ref{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_receiver_copy__call": flow_receiver_copy__call,
	"flow_receiver_copy__generic": flow_receiver_copy__generic,
	"flow_receiver_copy__closure": flow_receiver_copy__closure,
	"flow_receiver_copy__iface": flow_receiver_copy__iface,
	"flow_receiver_copy__field": flow_receiver_copy__field,
	"flow_receiver_copy__elem": flow_receiver_copy__elem,
	"flow_receiver_copy__ref": flow_receiver_copy__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
