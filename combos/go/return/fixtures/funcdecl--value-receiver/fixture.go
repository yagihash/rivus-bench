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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:24:6 ctxCallE")
	c := flowVal_flow_receiver_copy__call{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

func flow_receiver_copy__call() {rt.P("fixture.go:35:6 flow_receiver_copy__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowVal_flow_receiver_copy__generic struct{ n int }

func (c flowVal_flow_receiver_copy__generic) get() int {rt.P("fixture.go:43:46 flowVal_flow_receiver_copy__generic.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__generic) bump(d int) int {rt.P("fixture.go:47:46 flowVal_flow_receiver_copy__generic.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy__generic() {rt.P("fixture.go:52:6 flow_receiver_copy__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:58:6 ctxGenE")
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

type flowVal_flow_receiver_copy__closure struct{ n int }

func (c flowVal_flow_receiver_copy__closure) get() int {rt.P("fixture.go:72:46 flowVal_flow_receiver_copy__closure.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__closure) bump(d int) int {rt.P("fixture.go:76:46 flowVal_flow_receiver_copy__closure.bump")
	c.n += d
	return c.n
}

func flow_receiver_copy__closure() {rt.P("fixture.go:81:6 flow_receiver_copy__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:83:11 func-lit")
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

func (c flowVal_flow_receiver_copy__iface) get() int {rt.P("fixture.go:99:44 flowVal_flow_receiver_copy__iface.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__iface) bump(d int) int {rt.P("fixture.go:103:44 flowVal_flow_receiver_copy__iface.bump")
	c.n += d
	return c.n
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:112:17 ctxImplE.Run")
	c := flowVal_flow_receiver_copy__iface{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

func flow_receiver_copy__iface() {rt.P("fixture.go:123:6 flow_receiver_copy__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowVal_flow_receiver_copy__field struct{ n int }

func (c flowVal_flow_receiver_copy__field) get() int {rt.P("fixture.go:132:44 flowVal_flow_receiver_copy__field.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__field) bump(d int) int {rt.P("fixture.go:136:44 flowVal_flow_receiver_copy__field.bump")
	c.n += d
	return c.n
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:143:22 ctxBoxE.Run")
	c := flowVal_flow_receiver_copy__field{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	ctxB.f = r
}

func flow_receiver_copy__field() {rt.P("fixture.go:154:6 flow_receiver_copy__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowVal_flow_receiver_copy__elem struct{ n int }

func (c flowVal_flow_receiver_copy__elem) get() int {rt.P("fixture.go:164:43 flowVal_flow_receiver_copy__elem.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__elem) bump(d int) int {rt.P("fixture.go:168:43 flowVal_flow_receiver_copy__elem.bump")
	c.n += d
	return c.n
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:173:6 ctxElemE")
	c := flowVal_flow_receiver_copy__elem{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return []int{r}
}

func flow_receiver_copy__elem() {rt.P("fixture.go:184:6 flow_receiver_copy__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowVal_flow_receiver_copy__ref struct{ n int }

func (c flowVal_flow_receiver_copy__ref) get() int {rt.P("fixture.go:193:42 flowVal_flow_receiver_copy__ref.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__ref) bump(d int) int {rt.P("fixture.go:197:42 flowVal_flow_receiver_copy__ref.bump")
	c.n += d
	return c.n
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:202:6 ctxOutE")
	c := flowVal_flow_receiver_copy__ref{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	*ctxO = r
}

func flow_receiver_copy__ref() {rt.P("fixture.go:213:6 flow_receiver_copy__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowVal_ctrl_1__call struct{ n int }

func (c flowVal_ctrl_1__call) get() int {rt.P("fixture.go:223:31 flowVal_ctrl_1__call.get")
	return c.n
}

func (c flowVal_ctrl_1__call) bump(d int) int {rt.P("fixture.go:227:31 flowVal_ctrl_1__call.bump")
	c.n += d
	return c.n
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:232:6 ctxCallC")
	c := flowVal_ctrl_1__call{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:243:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowVal_ctrl_1__generic struct{ n int }

func (c flowVal_ctrl_1__generic) get() int {rt.P("fixture.go:251:34 flowVal_ctrl_1__generic.get")
	return c.n
}

func (c flowVal_ctrl_1__generic) bump(d int) int {rt.P("fixture.go:255:34 flowVal_ctrl_1__generic.bump")
	c.n += d
	return c.n
}

func ctrl_1__generic() {rt.P("fixture.go:260:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:266:6 ctxGenC")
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

type flowVal_ctrl_1__closure struct{ n int }

func (c flowVal_ctrl_1__closure) get() int {rt.P("fixture.go:280:34 flowVal_ctrl_1__closure.get")
	return c.n
}

func (c flowVal_ctrl_1__closure) bump(d int) int {rt.P("fixture.go:284:34 flowVal_ctrl_1__closure.bump")
	c.n += d
	return c.n
}

func ctrl_1__closure() {rt.P("fixture.go:289:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:291:11 func-lit")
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

func (c flowVal_ctrl_1__iface) get() int {rt.P("fixture.go:307:32 flowVal_ctrl_1__iface.get")
	return c.n
}

func (c flowVal_ctrl_1__iface) bump(d int) int {rt.P("fixture.go:311:32 flowVal_ctrl_1__iface.bump")
	c.n += d
	return c.n
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:320:17 ctxImplC.Run")
	c := flowVal_ctrl_1__iface{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:331:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowVal_ctrl_1__field struct{ n int }

func (c flowVal_ctrl_1__field) get() int {rt.P("fixture.go:340:32 flowVal_ctrl_1__field.get")
	return c.n
}

func (c flowVal_ctrl_1__field) bump(d int) int {rt.P("fixture.go:344:32 flowVal_ctrl_1__field.bump")
	c.n += d
	return c.n
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:351:22 ctxBoxC.Run")
	c := flowVal_ctrl_1__field{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:362:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowVal_ctrl_1__elem struct{ n int }

func (c flowVal_ctrl_1__elem) get() int {rt.P("fixture.go:372:31 flowVal_ctrl_1__elem.get")
	return c.n
}

func (c flowVal_ctrl_1__elem) bump(d int) int {rt.P("fixture.go:376:31 flowVal_ctrl_1__elem.bump")
	c.n += d
	return c.n
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:381:6 ctxElemC")
	c := flowVal_ctrl_1__elem{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:392:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowVal_ctrl_1__ref struct{ n int }

func (c flowVal_ctrl_1__ref) get() int {rt.P("fixture.go:401:30 flowVal_ctrl_1__ref.get")
	return c.n
}

func (c flowVal_ctrl_1__ref) bump(d int) int {rt.P("fixture.go:405:30 flowVal_ctrl_1__ref.bump")
	c.n += d
	return c.n
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:410:6 ctxOutC")
	c := flowVal_ctrl_1__ref{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:421:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
