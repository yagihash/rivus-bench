package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowCounter_flow_returned_capture__call(n int) func() int {rt.P("fixture.go:13:6 flowCounter_flow_returned_capture__call")
	return func() int {rt.P("fixture.go:14:9 func-lit")
		n += 0
		return n
	}
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:20:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__call(a)
	r := c()
	sink(r)
}

func flow_returned_capture__call() {rt.P("fixture.go:29:6 flow_returned_capture__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowCounter_flow_returned_capture__generic(n int) func() int {rt.P("fixture.go:34:6 flowCounter_flow_returned_capture__generic")
	return func() int {rt.P("fixture.go:35:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture__generic() {rt.P("fixture.go:41:6 flow_returned_capture__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:46:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__generic(a)
	r := c()
	sink(r)
}

func flowCounter_flow_returned_capture__closure(n int) func() int {rt.P("fixture.go:56:6 flowCounter_flow_returned_capture__closure")
	return func() int {rt.P("fixture.go:57:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture__closure() {rt.P("fixture.go:63:6 flow_returned_capture__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:65:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		c := flowCounter_flow_returned_capture__closure(a)
		r := c()
		sink(r)
	}
	ctxCl()
}

func flowCounter_flow_returned_capture__iface(n int) func() int {rt.P("fixture.go:76:6 flowCounter_flow_returned_capture__iface")
	return func() int {rt.P("fixture.go:77:9 func-lit")
		n += 0
		return n
	}
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:87:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__iface(a)
	r := c()
	sink(r)
}

func flow_returned_capture__iface() {rt.P("fixture.go:96:6 flow_returned_capture__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowCounter_flow_returned_capture__field(n int) func() int {rt.P("fixture.go:102:6 flowCounter_flow_returned_capture__field")
	return func() int {rt.P("fixture.go:103:9 func-lit")
		n += 0
		return n
	}
}

type ctxBoxE struct{ f int }

func flow_returned_capture__field() {rt.P("fixture.go:111:6 flow_returned_capture__field")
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

func flowCounter_flow_returned_capture__elem(n int) func() int {rt.P("fixture.go:124:6 flowCounter_flow_returned_capture__elem")
	return func() int {rt.P("fixture.go:125:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture__elem() {rt.P("fixture.go:131:6 flow_returned_capture__elem")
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

func flowCounter_flow_returned_capture__ref(n int) func() int {rt.P("fixture.go:143:6 flowCounter_flow_returned_capture__ref")
	return func() int {rt.P("fixture.go:144:9 func-lit")
		n += 0
		return n
	}
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:150:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_returned_capture__ref() {rt.P("fixture.go:154:6 flow_returned_capture__ref")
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

func flowCounter_ctrl_1__call(n int) func() int {rt.P("fixture.go:167:6 flowCounter_ctrl_1__call")
	return func() int {rt.P("fixture.go:168:9 func-lit")
		n += 0
		return n
	}
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:174:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__call(a)
	r := c()
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:183:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowCounter_ctrl_1__generic(n int) func() int {rt.P("fixture.go:188:6 flowCounter_ctrl_1__generic")
	return func() int {rt.P("fixture.go:189:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1__generic() {rt.P("fixture.go:195:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:200:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__generic(a)
	r := c()
	sink(r)
}

func flowCounter_ctrl_1__closure(n int) func() int {rt.P("fixture.go:210:6 flowCounter_ctrl_1__closure")
	return func() int {rt.P("fixture.go:211:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1__closure() {rt.P("fixture.go:217:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:219:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		c := flowCounter_ctrl_1__closure(a)
		r := c()
		sink(r)
	}
	ctxCl()
}

func flowCounter_ctrl_1__iface(n int) func() int {rt.P("fixture.go:230:6 flowCounter_ctrl_1__iface")
	return func() int {rt.P("fixture.go:231:9 func-lit")
		n += 0
		return n
	}
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:241:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__iface(a)
	r := c()
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:250:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowCounter_ctrl_1__field(n int) func() int {rt.P("fixture.go:256:6 flowCounter_ctrl_1__field")
	return func() int {rt.P("fixture.go:257:9 func-lit")
		n += 0
		return n
	}
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:265:6 ctrl_1__field")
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

func flowCounter_ctrl_1__elem(n int) func() int {rt.P("fixture.go:278:6 flowCounter_ctrl_1__elem")
	return func() int {rt.P("fixture.go:279:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1__elem() {rt.P("fixture.go:285:6 ctrl_1__elem")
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

func flowCounter_ctrl_1__ref(n int) func() int {rt.P("fixture.go:297:6 flowCounter_ctrl_1__ref")
	return func() int {rt.P("fixture.go:298:9 func-lit")
		n += 0
		return n
	}
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:304:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:308:6 ctrl_1__ref")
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
	"flow_returned_capture__closure": flow_returned_capture__closure,
	"flow_returned_capture__iface": flow_returned_capture__iface,
	"flow_returned_capture__field": flow_returned_capture__field,
	"flow_returned_capture__elem": flow_returned_capture__elem,
	"flow_returned_capture__ref": flow_returned_capture__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
