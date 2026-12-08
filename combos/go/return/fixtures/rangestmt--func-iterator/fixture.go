package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSeqflow_iterator_yield__call(n int) func(func(int) bool) {rt.P("fixture.go:13:6 flowSeqflow_iterator_yield__call")
	return func(yield func(int) bool) {rt.P("fixture.go:14:9 func-lit")
		yield(n)
	}
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:19:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__call(x) {rt.PB("fixture.go:24:2 range-body")
		r = v
	}
	return r
}

func flow_iterator_yield__call() {rt.P("fixture.go:30:6 flow_iterator_yield__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowSeqflow_iterator_yield__generic(n int) func(func(int) bool) {rt.P("fixture.go:36:6 flowSeqflow_iterator_yield__generic")
	return func(yield func(int) bool) {rt.P("fixture.go:37:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__generic() {rt.P("fixture.go:42:6 flow_iterator_yield__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:48:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__generic(x) {rt.PB("fixture.go:54:2 range-body")
		r = v
	}
	return r
}

func flowSeqflow_iterator_yield__closure(n int) func(func(int) bool) {rt.P("fixture.go:60:6 flowSeqflow_iterator_yield__closure")
	return func(yield func(int) bool) {rt.P("fixture.go:61:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__closure() {rt.P("fixture.go:66:6 flow_iterator_yield__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:68:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		r := 0
		for v := range flowSeqflow_iterator_yield__closure(x) {rt.PB("fixture.go:73:3 range-body")
			r = v
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowSeqflow_iterator_yield__iface(n int) func(func(int) bool) {rt.P("fixture.go:82:6 flowSeqflow_iterator_yield__iface")
	return func(yield func(int) bool) {rt.P("fixture.go:83:9 func-lit")
		yield(n)
	}
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:92:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__iface(x) {rt.PB("fixture.go:97:2 range-body")
		r = v
	}
	return r
}

func flow_iterator_yield__iface() {rt.P("fixture.go:103:6 flow_iterator_yield__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowSeqflow_iterator_yield__field(n int) func(func(int) bool) {rt.P("fixture.go:110:6 flowSeqflow_iterator_yield__field")
	return func(yield func(int) bool) {rt.P("fixture.go:111:9 func-lit")
		yield(n)
	}
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:118:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__field(x) {rt.PB("fixture.go:123:2 range-body")
		r = v
	}
	ctxB.f = r
}

func flow_iterator_yield__field() {rt.P("fixture.go:129:6 flow_iterator_yield__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowSeqflow_iterator_yield__elem(n int) func(func(int) bool) {rt.P("fixture.go:137:6 flowSeqflow_iterator_yield__elem")
	return func(yield func(int) bool) {rt.P("fixture.go:138:9 func-lit")
		yield(n)
	}
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:143:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__elem(x) {rt.PB("fixture.go:148:2 range-body")
		r = v
	}
	return []int{r}
}

func flow_iterator_yield__elem() {rt.P("fixture.go:154:6 flow_iterator_yield__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowSeqflow_iterator_yield__ref(n int) func(func(int) bool) {rt.P("fixture.go:161:6 flowSeqflow_iterator_yield__ref")
	return func(yield func(int) bool) {rt.P("fixture.go:162:9 func-lit")
		yield(n)
	}
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:167:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__ref(x) {rt.PB("fixture.go:172:2 range-body")
		r = v
	}
	*ctxO = r
}

func flow_iterator_yield__ref() {rt.P("fixture.go:178:6 flow_iterator_yield__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowSeqctrl_1__call(n int) func(func(int) bool) {rt.P("fixture.go:186:6 flowSeqctrl_1__call")
	return func(yield func(int) bool) {rt.P("fixture.go:187:9 func-lit")
		yield(n)
	}
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:192:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__call(x) {rt.PB("fixture.go:197:2 range-body")
		r = v
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:203:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowSeqctrl_1__generic(n int) func(func(int) bool) {rt.P("fixture.go:209:6 flowSeqctrl_1__generic")
	return func(yield func(int) bool) {rt.P("fixture.go:210:9 func-lit")
		yield(n)
	}
}

func ctrl_1__generic() {rt.P("fixture.go:215:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:221:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__generic(x) {rt.PB("fixture.go:227:2 range-body")
		r = v
	}
	return r
}

func flowSeqctrl_1__closure(n int) func(func(int) bool) {rt.P("fixture.go:233:6 flowSeqctrl_1__closure")
	return func(yield func(int) bool) {rt.P("fixture.go:234:9 func-lit")
		yield(n)
	}
}

func ctrl_1__closure() {rt.P("fixture.go:239:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:241:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		r := 0
		for v := range flowSeqctrl_1__closure(x) {rt.PB("fixture.go:246:3 range-body")
			r = v
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowSeqctrl_1__iface(n int) func(func(int) bool) {rt.P("fixture.go:255:6 flowSeqctrl_1__iface")
	return func(yield func(int) bool) {rt.P("fixture.go:256:9 func-lit")
		yield(n)
	}
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:265:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__iface(x) {rt.PB("fixture.go:270:2 range-body")
		r = v
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:276:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowSeqctrl_1__field(n int) func(func(int) bool) {rt.P("fixture.go:283:6 flowSeqctrl_1__field")
	return func(yield func(int) bool) {rt.P("fixture.go:284:9 func-lit")
		yield(n)
	}
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:291:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__field(x) {rt.PB("fixture.go:296:2 range-body")
		r = v
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:302:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowSeqctrl_1__elem(n int) func(func(int) bool) {rt.P("fixture.go:310:6 flowSeqctrl_1__elem")
	return func(yield func(int) bool) {rt.P("fixture.go:311:9 func-lit")
		yield(n)
	}
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:316:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__elem(x) {rt.PB("fixture.go:321:2 range-body")
		r = v
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:327:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowSeqctrl_1__ref(n int) func(func(int) bool) {rt.P("fixture.go:334:6 flowSeqctrl_1__ref")
	return func(yield func(int) bool) {rt.P("fixture.go:335:9 func-lit")
		yield(n)
	}
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:340:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__ref(x) {rt.PB("fixture.go:345:2 range-body")
		r = v
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:351:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_iterator_yield__call": flow_iterator_yield__call,
	"flow_iterator_yield__generic": flow_iterator_yield__generic,
	"flow_iterator_yield__closure": flow_iterator_yield__closure,
	"flow_iterator_yield__iface": flow_iterator_yield__iface,
	"flow_iterator_yield__field": flow_iterator_yield__field,
	"flow_iterator_yield__elem": flow_iterator_yield__elem,
	"flow_iterator_yield__ref": flow_iterator_yield__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
