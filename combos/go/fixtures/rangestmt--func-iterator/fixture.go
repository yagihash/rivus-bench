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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:19:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__call(x) {rt.PB("fixture.go:24:2 range-body")
		r = v
	}
	sink(r)
}

func flow_iterator_yield__call() {rt.P("fixture.go:30:6 flow_iterator_yield__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowSeqflow_iterator_yield__generic(n int) func(func(int) bool) {rt.P("fixture.go:35:6 flowSeqflow_iterator_yield__generic")
	return func(yield func(int) bool) {rt.P("fixture.go:36:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__generic() {rt.P("fixture.go:41:6 flow_iterator_yield__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:46:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__generic(x) {rt.PB("fixture.go:52:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqflow_iterator_yield__closure(n int) func(func(int) bool) {rt.P("fixture.go:58:6 flowSeqflow_iterator_yield__closure")
	return func(yield func(int) bool) {rt.P("fixture.go:59:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__closure() {rt.P("fixture.go:64:6 flow_iterator_yield__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:66:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		r := 0
		for v := range flowSeqflow_iterator_yield__closure(x) {rt.PB("fixture.go:71:3 range-body")
			r = v
		}
		sink(r)
	}
	ctxCl()
}

func flowSeqflow_iterator_yield__iface(n int) func(func(int) bool) {rt.P("fixture.go:79:6 flowSeqflow_iterator_yield__iface")
	return func(yield func(int) bool) {rt.P("fixture.go:80:9 func-lit")
		yield(n)
	}
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:89:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__iface(x) {rt.PB("fixture.go:94:2 range-body")
		r = v
	}
	sink(r)
}

func flow_iterator_yield__iface() {rt.P("fixture.go:100:6 flow_iterator_yield__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowSeqflow_iterator_yield__field(n int) func(func(int) bool) {rt.P("fixture.go:106:6 flowSeqflow_iterator_yield__field")
	return func(yield func(int) bool) {rt.P("fixture.go:107:9 func-lit")
		yield(n)
	}
}

type ctxBoxE struct{ f int }

func flow_iterator_yield__field() {rt.P("fixture.go:114:6 flow_iterator_yield__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__field(x) {rt.PB("fixture.go:123:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqflow_iterator_yield__elem(n int) func(func(int) bool) {rt.P("fixture.go:129:6 flowSeqflow_iterator_yield__elem")
	return func(yield func(int) bool) {rt.P("fixture.go:130:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__elem() {rt.P("fixture.go:135:6 flow_iterator_yield__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__elem(x) {rt.PB("fixture.go:143:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqflow_iterator_yield__ref(n int) func(func(int) bool) {rt.P("fixture.go:149:6 flowSeqflow_iterator_yield__ref")
	return func(yield func(int) bool) {rt.P("fixture.go:150:9 func-lit")
		yield(n)
	}
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:155:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_iterator_yield__ref() {rt.P("fixture.go:159:6 flow_iterator_yield__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__ref(x) {rt.PB("fixture.go:168:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__call(n int) func(func(int) bool) {rt.P("fixture.go:174:6 flowSeqctrl_1__call")
	return func(yield func(int) bool) {rt.P("fixture.go:175:9 func-lit")
		yield(n)
	}
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:180:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__call(x) {rt.PB("fixture.go:185:2 range-body")
		r = v
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:191:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowSeqctrl_1__generic(n int) func(func(int) bool) {rt.P("fixture.go:196:6 flowSeqctrl_1__generic")
	return func(yield func(int) bool) {rt.P("fixture.go:197:9 func-lit")
		yield(n)
	}
}

func ctrl_1__generic() {rt.P("fixture.go:202:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:207:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__generic(x) {rt.PB("fixture.go:213:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__closure(n int) func(func(int) bool) {rt.P("fixture.go:219:6 flowSeqctrl_1__closure")
	return func(yield func(int) bool) {rt.P("fixture.go:220:9 func-lit")
		yield(n)
	}
}

func ctrl_1__closure() {rt.P("fixture.go:225:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:227:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		r := 0
		for v := range flowSeqctrl_1__closure(x) {rt.PB("fixture.go:232:3 range-body")
			r = v
		}
		sink(r)
	}
	ctxCl()
}

func flowSeqctrl_1__iface(n int) func(func(int) bool) {rt.P("fixture.go:240:6 flowSeqctrl_1__iface")
	return func(yield func(int) bool) {rt.P("fixture.go:241:9 func-lit")
		yield(n)
	}
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:250:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__iface(x) {rt.PB("fixture.go:255:2 range-body")
		r = v
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:261:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowSeqctrl_1__field(n int) func(func(int) bool) {rt.P("fixture.go:267:6 flowSeqctrl_1__field")
	return func(yield func(int) bool) {rt.P("fixture.go:268:9 func-lit")
		yield(n)
	}
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:275:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__field(x) {rt.PB("fixture.go:284:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__elem(n int) func(func(int) bool) {rt.P("fixture.go:290:6 flowSeqctrl_1__elem")
	return func(yield func(int) bool) {rt.P("fixture.go:291:9 func-lit")
		yield(n)
	}
}

func ctrl_1__elem() {rt.P("fixture.go:296:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__elem(x) {rt.PB("fixture.go:304:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__ref(n int) func(func(int) bool) {rt.P("fixture.go:310:6 flowSeqctrl_1__ref")
	return func(yield func(int) bool) {rt.P("fixture.go:311:9 func-lit")
		yield(n)
	}
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:316:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:320:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__ref(x) {rt.PB("fixture.go:329:2 range-body")
		r = v
	}
	sink(r)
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
