package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/funclit--returned/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:21:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__call(a)
	r := c()
	sink(r)
}

func flow_returned_capture__call() {rt.P("fixture.go:30:6 flow_returned_capture__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowCounter_flow_returned_capture__generic(n int) func() int {rt.P("fixture.go:35:6 flowCounter_flow_returned_capture__generic")
	return func() int {rt.P("fixture.go:36:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture__generic() {rt.P("fixture.go:42:6 flow_returned_capture__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:47:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__generic(a)
	r := c()
	sink(r)
}

func flowCounter_flow_returned_capture__file(n int) func() int {rt.P("fixture.go:57:6 flowCounter_flow_returned_capture__file")
	return func() int {rt.P("fixture.go:58:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture__file() {rt.P("fixture.go:64:6 flow_returned_capture__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_returned_capture__pkg() {rt.P("fixture.go:69:6 flow_returned_capture__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flowCounter_flow_returned_capture__closure(n int) func() int {rt.P("fixture.go:74:6 flowCounter_flow_returned_capture__closure")
	return func() int {rt.P("fixture.go:75:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture__closure() {rt.P("fixture.go:81:6 flow_returned_capture__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:83:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		c := flowCounter_flow_returned_capture__closure(a)
		r := c()
		sink(r)
	}
	ctxCl()
}

func flowCounter_flow_returned_capture__iface(n int) func() int {rt.P("fixture.go:94:6 flowCounter_flow_returned_capture__iface")
	return func() int {rt.P("fixture.go:95:9 func-lit")
		n += 0
		return n
	}
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:105:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__iface(a)
	r := c()
	sink(r)
}

func flow_returned_capture__iface() {rt.P("fixture.go:114:6 flow_returned_capture__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowCounter_flow_returned_capture__field(n int) func() int {rt.P("fixture.go:120:6 flowCounter_flow_returned_capture__field")
	return func() int {rt.P("fixture.go:121:9 func-lit")
		n += 0
		return n
	}
}

type ctxBoxE struct{ f int }

func flow_returned_capture__field() {rt.P("fixture.go:129:6 flow_returned_capture__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__field(a)
	r := c()
	sink(r)
}

func flowCounter_flow_returned_capture__elem(n int) func() int {rt.P("fixture.go:142:6 flowCounter_flow_returned_capture__elem")
	return func() int {rt.P("fixture.go:143:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture__elem() {rt.P("fixture.go:149:6 flow_returned_capture__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__elem(a)
	r := c()
	sink(r)
}

func flowCounter_flow_returned_capture__ref(n int) func() int {rt.P("fixture.go:161:6 flowCounter_flow_returned_capture__ref")
	return func() int {rt.P("fixture.go:162:9 func-lit")
		n += 0
		return n
	}
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:168:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_returned_capture__ref() {rt.P("fixture.go:172:6 flow_returned_capture__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__ref(a)
	r := c()
	sink(r)
}

func flowCounter_ctrl_1__call(n int) func() int {rt.P("fixture.go:185:6 flowCounter_ctrl_1__call")
	return func() int {rt.P("fixture.go:186:9 func-lit")
		n += 0
		return n
	}
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:192:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__call(a)
	r := c()
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:201:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowCounter_ctrl_1__generic(n int) func() int {rt.P("fixture.go:206:6 flowCounter_ctrl_1__generic")
	return func() int {rt.P("fixture.go:207:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1__generic() {rt.P("fixture.go:213:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:218:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__generic(a)
	r := c()
	sink(r)
}

func flowCounter_ctrl_1__file(n int) func() int {rt.P("fixture.go:228:6 flowCounter_ctrl_1__file")
	return func() int {rt.P("fixture.go:229:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1__file() {rt.P("fixture.go:235:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:240:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func flowCounter_ctrl_1__closure(n int) func() int {rt.P("fixture.go:245:6 flowCounter_ctrl_1__closure")
	return func() int {rt.P("fixture.go:246:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1__closure() {rt.P("fixture.go:252:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:254:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		c := flowCounter_ctrl_1__closure(a)
		r := c()
		sink(r)
	}
	ctxCl()
}

func flowCounter_ctrl_1__iface(n int) func() int {rt.P("fixture.go:265:6 flowCounter_ctrl_1__iface")
	return func() int {rt.P("fixture.go:266:9 func-lit")
		n += 0
		return n
	}
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:276:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__iface(a)
	r := c()
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:285:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowCounter_ctrl_1__field(n int) func() int {rt.P("fixture.go:291:6 flowCounter_ctrl_1__field")
	return func() int {rt.P("fixture.go:292:9 func-lit")
		n += 0
		return n
	}
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:300:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__field(a)
	r := c()
	sink(r)
}

func flowCounter_ctrl_1__elem(n int) func() int {rt.P("fixture.go:313:6 flowCounter_ctrl_1__elem")
	return func() int {rt.P("fixture.go:314:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1__elem() {rt.P("fixture.go:320:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__elem(a)
	r := c()
	sink(r)
}

func flowCounter_ctrl_1__ref(n int) func() int {rt.P("fixture.go:332:6 flowCounter_ctrl_1__ref")
	return func() int {rt.P("fixture.go:333:9 func-lit")
		n += 0
		return n
	}
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:339:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:343:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__ref(a)
	r := c()
	sink(r)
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
