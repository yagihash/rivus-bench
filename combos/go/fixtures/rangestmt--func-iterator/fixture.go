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

func flowSeqflow_iterator_yield__file(n int) func(func(int) bool) {rt.P("fixture.go:59:6 flowSeqflow_iterator_yield__file")
	return func(yield func(int) bool) {rt.P("fixture.go:60:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__file() {rt.P("fixture.go:65:6 flow_iterator_yield__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_iterator_yield__pkg() {rt.P("fixture.go:70:6 flow_iterator_yield__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flowSeqflow_iterator_yield__closure(n int) func(func(int) bool) {rt.P("fixture.go:75:6 flowSeqflow_iterator_yield__closure")
	return func(yield func(int) bool) {rt.P("fixture.go:76:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__closure() {rt.P("fixture.go:81:6 flow_iterator_yield__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:83:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		r := 0
		for v := range flowSeqflow_iterator_yield__closure(x) {rt.PB("fixture.go:88:3 range-body")
			r = v
		}
		sink(r)
	}
	ctxCl()
}

func flowSeqflow_iterator_yield__iface(n int) func(func(int) bool) {rt.P("fixture.go:96:6 flowSeqflow_iterator_yield__iface")
	return func(yield func(int) bool) {rt.P("fixture.go:97:9 func-lit")
		yield(n)
	}
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:106:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__iface(x) {rt.PB("fixture.go:111:2 range-body")
		r = v
	}
	sink(r)
}

func flow_iterator_yield__iface() {rt.P("fixture.go:117:6 flow_iterator_yield__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowSeqflow_iterator_yield__field(n int) func(func(int) bool) {rt.P("fixture.go:123:6 flowSeqflow_iterator_yield__field")
	return func(yield func(int) bool) {rt.P("fixture.go:124:9 func-lit")
		yield(n)
	}
}

type ctxBoxE struct{ f int }

func flow_iterator_yield__field() {rt.P("fixture.go:131:6 flow_iterator_yield__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__field(x) {rt.PB("fixture.go:140:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqflow_iterator_yield__elem(n int) func(func(int) bool) {rt.P("fixture.go:146:6 flowSeqflow_iterator_yield__elem")
	return func(yield func(int) bool) {rt.P("fixture.go:147:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__elem() {rt.P("fixture.go:152:6 flow_iterator_yield__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__elem(x) {rt.PB("fixture.go:160:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqflow_iterator_yield__ref(n int) func(func(int) bool) {rt.P("fixture.go:166:6 flowSeqflow_iterator_yield__ref")
	return func(yield func(int) bool) {rt.P("fixture.go:167:9 func-lit")
		yield(n)
	}
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:172:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_iterator_yield__ref() {rt.P("fixture.go:176:6 flow_iterator_yield__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__ref(x) {rt.PB("fixture.go:185:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__call(n int) func(func(int) bool) {rt.P("fixture.go:191:6 flowSeqctrl_1__call")
	return func(yield func(int) bool) {rt.P("fixture.go:192:9 func-lit")
		yield(n)
	}
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:197:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__call(x) {rt.PB("fixture.go:202:2 range-body")
		r = v
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:208:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowSeqctrl_1__generic(n int) func(func(int) bool) {rt.P("fixture.go:213:6 flowSeqctrl_1__generic")
	return func(yield func(int) bool) {rt.P("fixture.go:214:9 func-lit")
		yield(n)
	}
}

func ctrl_1__generic() {rt.P("fixture.go:219:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:224:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__generic(x) {rt.PB("fixture.go:230:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__file(n int) func(func(int) bool) {rt.P("fixture.go:236:6 flowSeqctrl_1__file")
	return func(yield func(int) bool) {rt.P("fixture.go:237:9 func-lit")
		yield(n)
	}
}

func ctrl_1__file() {rt.P("fixture.go:242:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:247:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func flowSeqctrl_1__closure(n int) func(func(int) bool) {rt.P("fixture.go:252:6 flowSeqctrl_1__closure")
	return func(yield func(int) bool) {rt.P("fixture.go:253:9 func-lit")
		yield(n)
	}
}

func ctrl_1__closure() {rt.P("fixture.go:258:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:260:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		r := 0
		for v := range flowSeqctrl_1__closure(x) {rt.PB("fixture.go:265:3 range-body")
			r = v
		}
		sink(r)
	}
	ctxCl()
}

func flowSeqctrl_1__iface(n int) func(func(int) bool) {rt.P("fixture.go:273:6 flowSeqctrl_1__iface")
	return func(yield func(int) bool) {rt.P("fixture.go:274:9 func-lit")
		yield(n)
	}
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:283:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__iface(x) {rt.PB("fixture.go:288:2 range-body")
		r = v
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:294:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowSeqctrl_1__field(n int) func(func(int) bool) {rt.P("fixture.go:300:6 flowSeqctrl_1__field")
	return func(yield func(int) bool) {rt.P("fixture.go:301:9 func-lit")
		yield(n)
	}
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:308:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__field(x) {rt.PB("fixture.go:317:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__elem(n int) func(func(int) bool) {rt.P("fixture.go:323:6 flowSeqctrl_1__elem")
	return func(yield func(int) bool) {rt.P("fixture.go:324:9 func-lit")
		yield(n)
	}
}

func ctrl_1__elem() {rt.P("fixture.go:329:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__elem(x) {rt.PB("fixture.go:337:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__ref(n int) func(func(int) bool) {rt.P("fixture.go:343:6 flowSeqctrl_1__ref")
	return func(yield func(int) bool) {rt.P("fixture.go:344:9 func-lit")
		yield(n)
	}
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:349:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:353:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__ref(x) {rt.PB("fixture.go:362:2 range-body")
		r = v
	}
	sink(r)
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
