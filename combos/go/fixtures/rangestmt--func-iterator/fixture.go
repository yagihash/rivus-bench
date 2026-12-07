package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/rangestmt--func-iterator/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSeqflow_iterator_yield__call(n int) func(func(int) bool) {rt.P("fixture.go:14:6 flowSeqflow_iterator_yield__call")
	return func(yield func(int) bool) {rt.P("fixture.go:15:9 func-lit")
		yield(n)
	}
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:20:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__call(x) {rt.PB("fixture.go:25:2 range-body")
		r = v
	}
	sink(r)
}

func flow_iterator_yield__call() {rt.P("fixture.go:31:6 flow_iterator_yield__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowSeqflow_iterator_yield__generic(n int) func(func(int) bool) {rt.P("fixture.go:36:6 flowSeqflow_iterator_yield__generic")
	return func(yield func(int) bool) {rt.P("fixture.go:37:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__generic() {rt.P("fixture.go:42:6 flow_iterator_yield__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:47:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__generic(x) {rt.PB("fixture.go:53:2 range-body")
		r = v
	}
	sink(r)
}

func flow_iterator_yield__pkg() {rt.P("fixture.go:59:6 flow_iterator_yield__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flowSeqflow_iterator_yield__closure(n int) func(func(int) bool) {rt.P("fixture.go:64:6 flowSeqflow_iterator_yield__closure")
	return func(yield func(int) bool) {rt.P("fixture.go:65:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__closure() {rt.P("fixture.go:70:6 flow_iterator_yield__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:72:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		r := 0
		for v := range flowSeqflow_iterator_yield__closure(x) {rt.PB("fixture.go:77:3 range-body")
			r = v
		}
		sink(r)
	}
	ctxCl()
}

func flowSeqflow_iterator_yield__iface(n int) func(func(int) bool) {rt.P("fixture.go:85:6 flowSeqflow_iterator_yield__iface")
	return func(yield func(int) bool) {rt.P("fixture.go:86:9 func-lit")
		yield(n)
	}
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:95:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__iface(x) {rt.PB("fixture.go:100:2 range-body")
		r = v
	}
	sink(r)
}

func flow_iterator_yield__iface() {rt.P("fixture.go:106:6 flow_iterator_yield__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowSeqflow_iterator_yield__field(n int) func(func(int) bool) {rt.P("fixture.go:112:6 flowSeqflow_iterator_yield__field")
	return func(yield func(int) bool) {rt.P("fixture.go:113:9 func-lit")
		yield(n)
	}
}

type ctxBoxE struct{ f int }

func flow_iterator_yield__field() {rt.P("fixture.go:120:6 flow_iterator_yield__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__field(x) {rt.PB("fixture.go:129:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqflow_iterator_yield__elem(n int) func(func(int) bool) {rt.P("fixture.go:135:6 flowSeqflow_iterator_yield__elem")
	return func(yield func(int) bool) {rt.P("fixture.go:136:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__elem() {rt.P("fixture.go:141:6 flow_iterator_yield__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__elem(x) {rt.PB("fixture.go:149:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqflow_iterator_yield__ref(n int) func(func(int) bool) {rt.P("fixture.go:155:6 flowSeqflow_iterator_yield__ref")
	return func(yield func(int) bool) {rt.P("fixture.go:156:9 func-lit")
		yield(n)
	}
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:161:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_iterator_yield__ref() {rt.P("fixture.go:165:6 flow_iterator_yield__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__ref(x) {rt.PB("fixture.go:174:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__call(n int) func(func(int) bool) {rt.P("fixture.go:180:6 flowSeqctrl_1__call")
	return func(yield func(int) bool) {rt.P("fixture.go:181:9 func-lit")
		yield(n)
	}
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:186:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__call(x) {rt.PB("fixture.go:191:2 range-body")
		r = v
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:197:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowSeqctrl_1__generic(n int) func(func(int) bool) {rt.P("fixture.go:202:6 flowSeqctrl_1__generic")
	return func(yield func(int) bool) {rt.P("fixture.go:203:9 func-lit")
		yield(n)
	}
}

func ctrl_1__generic() {rt.P("fixture.go:208:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:213:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__generic(x) {rt.PB("fixture.go:219:2 range-body")
		r = v
	}
	sink(r)
}

func ctrl_1__pkg() {rt.P("fixture.go:225:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func flowSeqctrl_1__closure(n int) func(func(int) bool) {rt.P("fixture.go:230:6 flowSeqctrl_1__closure")
	return func(yield func(int) bool) {rt.P("fixture.go:231:9 func-lit")
		yield(n)
	}
}

func ctrl_1__closure() {rt.P("fixture.go:236:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:238:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		r := 0
		for v := range flowSeqctrl_1__closure(x) {rt.PB("fixture.go:243:3 range-body")
			r = v
		}
		sink(r)
	}
	ctxCl()
}

func flowSeqctrl_1__iface(n int) func(func(int) bool) {rt.P("fixture.go:251:6 flowSeqctrl_1__iface")
	return func(yield func(int) bool) {rt.P("fixture.go:252:9 func-lit")
		yield(n)
	}
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:261:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__iface(x) {rt.PB("fixture.go:266:2 range-body")
		r = v
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:272:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowSeqctrl_1__field(n int) func(func(int) bool) {rt.P("fixture.go:278:6 flowSeqctrl_1__field")
	return func(yield func(int) bool) {rt.P("fixture.go:279:9 func-lit")
		yield(n)
	}
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:286:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__field(x) {rt.PB("fixture.go:295:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__elem(n int) func(func(int) bool) {rt.P("fixture.go:301:6 flowSeqctrl_1__elem")
	return func(yield func(int) bool) {rt.P("fixture.go:302:9 func-lit")
		yield(n)
	}
}

func ctrl_1__elem() {rt.P("fixture.go:307:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__elem(x) {rt.PB("fixture.go:315:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__ref(n int) func(func(int) bool) {rt.P("fixture.go:321:6 flowSeqctrl_1__ref")
	return func(yield func(int) bool) {rt.P("fixture.go:322:9 func-lit")
		yield(n)
	}
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:327:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:331:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__ref(x) {rt.PB("fixture.go:340:2 range-body")
		r = v
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_iterator_yield__call": flow_iterator_yield__call,
	"flow_iterator_yield__generic": flow_iterator_yield__generic,
	"flow_iterator_yield__pkg": flow_iterator_yield__pkg,
	"flow_iterator_yield__closure": flow_iterator_yield__closure,
	"flow_iterator_yield__iface": flow_iterator_yield__iface,
	"flow_iterator_yield__field": flow_iterator_yield__field,
	"flow_iterator_yield__elem": flow_iterator_yield__elem,
	"flow_iterator_yield__ref": flow_iterator_yield__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
