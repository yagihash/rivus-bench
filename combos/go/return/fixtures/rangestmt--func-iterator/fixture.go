package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/rangestmt--func-iterator/carrier"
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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:20:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__call(x) {rt.PB("fixture.go:25:2 range-body")
		r = v
	}
	return r
}

func flow_iterator_yield__call() {rt.P("fixture.go:31:6 flow_iterator_yield__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowSeqflow_iterator_yield__generic(n int) func(func(int) bool) {rt.P("fixture.go:37:6 flowSeqflow_iterator_yield__generic")
	return func(yield func(int) bool) {rt.P("fixture.go:38:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__generic() {rt.P("fixture.go:43:6 flow_iterator_yield__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:49:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__generic(x) {rt.PB("fixture.go:55:2 range-body")
		r = v
	}
	return r
}

func flowSeqflow_iterator_yield__file(n int) func(func(int) bool) {rt.P("fixture.go:61:6 flowSeqflow_iterator_yield__file")
	return func(yield func(int) bool) {rt.P("fixture.go:62:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__file() {rt.P("fixture.go:67:6 flow_iterator_yield__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_iterator_yield__pkg() {rt.P("fixture.go:73:6 flow_iterator_yield__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flowSeqflow_iterator_yield__closure(n int) func(func(int) bool) {rt.P("fixture.go:79:6 flowSeqflow_iterator_yield__closure")
	return func(yield func(int) bool) {rt.P("fixture.go:80:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__closure() {rt.P("fixture.go:85:6 flow_iterator_yield__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:87:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		r := 0
		for v := range flowSeqflow_iterator_yield__closure(x) {rt.PB("fixture.go:92:3 range-body")
			r = v
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowSeqflow_iterator_yield__iface(n int) func(func(int) bool) {rt.P("fixture.go:101:6 flowSeqflow_iterator_yield__iface")
	return func(yield func(int) bool) {rt.P("fixture.go:102:9 func-lit")
		yield(n)
	}
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:111:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__iface(x) {rt.PB("fixture.go:116:2 range-body")
		r = v
	}
	return r
}

func flow_iterator_yield__iface() {rt.P("fixture.go:122:6 flow_iterator_yield__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowSeqflow_iterator_yield__field(n int) func(func(int) bool) {rt.P("fixture.go:129:6 flowSeqflow_iterator_yield__field")
	return func(yield func(int) bool) {rt.P("fixture.go:130:9 func-lit")
		yield(n)
	}
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:137:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__field(x) {rt.PB("fixture.go:142:2 range-body")
		r = v
	}
	ctxB.f = r
}

func flow_iterator_yield__field() {rt.P("fixture.go:148:6 flow_iterator_yield__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowSeqflow_iterator_yield__elem(n int) func(func(int) bool) {rt.P("fixture.go:156:6 flowSeqflow_iterator_yield__elem")
	return func(yield func(int) bool) {rt.P("fixture.go:157:9 func-lit")
		yield(n)
	}
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:162:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__elem(x) {rt.PB("fixture.go:167:2 range-body")
		r = v
	}
	return []int{r}
}

func flow_iterator_yield__elem() {rt.P("fixture.go:173:6 flow_iterator_yield__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowSeqflow_iterator_yield__ref(n int) func(func(int) bool) {rt.P("fixture.go:180:6 flowSeqflow_iterator_yield__ref")
	return func(yield func(int) bool) {rt.P("fixture.go:181:9 func-lit")
		yield(n)
	}
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:186:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__ref(x) {rt.PB("fixture.go:191:2 range-body")
		r = v
	}
	*ctxO = r
}

func flow_iterator_yield__ref() {rt.P("fixture.go:197:6 flow_iterator_yield__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowSeqctrl_1__call(n int) func(func(int) bool) {rt.P("fixture.go:205:6 flowSeqctrl_1__call")
	return func(yield func(int) bool) {rt.P("fixture.go:206:9 func-lit")
		yield(n)
	}
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:211:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__call(x) {rt.PB("fixture.go:216:2 range-body")
		r = v
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:222:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowSeqctrl_1__generic(n int) func(func(int) bool) {rt.P("fixture.go:228:6 flowSeqctrl_1__generic")
	return func(yield func(int) bool) {rt.P("fixture.go:229:9 func-lit")
		yield(n)
	}
}

func ctrl_1__generic() {rt.P("fixture.go:234:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:240:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__generic(x) {rt.PB("fixture.go:246:2 range-body")
		r = v
	}
	return r
}

func flowSeqctrl_1__file(n int) func(func(int) bool) {rt.P("fixture.go:252:6 flowSeqctrl_1__file")
	return func(yield func(int) bool) {rt.P("fixture.go:253:9 func-lit")
		yield(n)
	}
}

func ctrl_1__file() {rt.P("fixture.go:258:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:264:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func flowSeqctrl_1__closure(n int) func(func(int) bool) {rt.P("fixture.go:270:6 flowSeqctrl_1__closure")
	return func(yield func(int) bool) {rt.P("fixture.go:271:9 func-lit")
		yield(n)
	}
}

func ctrl_1__closure() {rt.P("fixture.go:276:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:278:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		r := 0
		for v := range flowSeqctrl_1__closure(x) {rt.PB("fixture.go:283:3 range-body")
			r = v
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowSeqctrl_1__iface(n int) func(func(int) bool) {rt.P("fixture.go:292:6 flowSeqctrl_1__iface")
	return func(yield func(int) bool) {rt.P("fixture.go:293:9 func-lit")
		yield(n)
	}
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:302:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__iface(x) {rt.PB("fixture.go:307:2 range-body")
		r = v
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:313:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowSeqctrl_1__field(n int) func(func(int) bool) {rt.P("fixture.go:320:6 flowSeqctrl_1__field")
	return func(yield func(int) bool) {rt.P("fixture.go:321:9 func-lit")
		yield(n)
	}
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:328:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__field(x) {rt.PB("fixture.go:333:2 range-body")
		r = v
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:339:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowSeqctrl_1__elem(n int) func(func(int) bool) {rt.P("fixture.go:347:6 flowSeqctrl_1__elem")
	return func(yield func(int) bool) {rt.P("fixture.go:348:9 func-lit")
		yield(n)
	}
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:353:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__elem(x) {rt.PB("fixture.go:358:2 range-body")
		r = v
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:364:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowSeqctrl_1__ref(n int) func(func(int) bool) {rt.P("fixture.go:371:6 flowSeqctrl_1__ref")
	return func(yield func(int) bool) {rt.P("fixture.go:372:9 func-lit")
		yield(n)
	}
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:377:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__ref(x) {rt.PB("fixture.go:382:2 range-body")
		r = v
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:388:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_iterator_yield__call": flow_iterator_yield__call,
	"flow_iterator_yield__generic": flow_iterator_yield__generic,
	"flow_iterator_yield__file": flow_iterator_yield__file,
	"flow_iterator_yield__pkg": flow_iterator_yield__pkg,
	"flow_iterator_yield__closure": flow_iterator_yield__closure,
	"flow_iterator_yield__iface": flow_iterator_yield__iface,
	"flow_iterator_yield__field": flow_iterator_yield__field,
	"flow_iterator_yield__elem": flow_iterator_yield__elem,
	"flow_iterator_yield__ref": flow_iterator_yield__ref,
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
