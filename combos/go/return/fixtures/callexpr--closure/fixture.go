package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:15:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	return r
}

func flow_closure_capture__call() {rt.P("fixture.go:25:6 flow_closure_capture__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_closure_capture__generic() {rt.P("fixture.go:31:6 flow_closure_capture__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:37:6 ctxGenE")
	ctxSrc := int(ctxP)
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:40:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	return r
}

func flow_closure_capture__closure() {rt.P("fixture.go:50:6 flow_closure_capture__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:52:11 func-lit")
		k := ctxSrc
		f := func(n int) int {rt.P("fixture.go:54:8 func-lit")
			return n + k
		}
		n := 20
		u := 30
		_ = u
		r := f(n)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:71:17 ctxImplE.Run")
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:73:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	return r
}

func flow_closure_capture__iface() {rt.P("fixture.go:83:6 flow_closure_capture__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:92:22 ctxBoxE.Run")
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:94:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	ctxB.f = r
}

func flow_closure_capture__field() {rt.P("fixture.go:104:6 flow_closure_capture__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:112:6 ctxElemE")
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:114:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	return []int{r}
}

func flow_closure_capture__elem() {rt.P("fixture.go:124:6 flow_closure_capture__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:131:6 ctxOutE")
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:133:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	*ctxO = r
}

func flow_closure_capture__ref() {rt.P("fixture.go:143:6 flow_closure_capture__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:151:6 ctxCallC")
	k := 10
	f := func(n int) int {rt.P("fixture.go:153:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:163:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:169:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:175:6 ctxGenC")
	ctxSrc := int(ctxP)
	k := 10
	f := func(n int) int {rt.P("fixture.go:178:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:188:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:190:11 func-lit")
		k := 10
		f := func(n int) int {rt.P("fixture.go:192:8 func-lit")
			return n + k
		}
		n := 20
		u := ctxSrc
		_ = u
		r := f(n)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:209:17 ctxImplC.Run")
	k := 10
	f := func(n int) int {rt.P("fixture.go:211:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:221:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:230:22 ctxBoxC.Run")
	k := 10
	f := func(n int) int {rt.P("fixture.go:232:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:242:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:250:6 ctxElemC")
	k := 10
	f := func(n int) int {rt.P("fixture.go:252:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:262:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:269:6 ctxOutC")
	k := 10
	f := func(n int) int {rt.P("fixture.go:271:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:281:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_closure_capture__call": flow_closure_capture__call,
	"flow_closure_capture__generic": flow_closure_capture__generic,
	"flow_closure_capture__closure": flow_closure_capture__closure,
	"flow_closure_capture__iface": flow_closure_capture__iface,
	"flow_closure_capture__field": flow_closure_capture__field,
	"flow_closure_capture__elem": flow_closure_capture__elem,
	"flow_closure_capture__ref": flow_closure_capture__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
