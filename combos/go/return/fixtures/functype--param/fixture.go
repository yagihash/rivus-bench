package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_param_call__call_apply(f func(int) int, n int) int {rt.P("fixture.go:13:6 flow_param_call__call_apply")
	return f(n)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:17:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:21:7 func-lit")
		return n
	}
	r := flow_param_call__call_apply(f, x)
	return r
}

func flow_param_call__call() {rt.P("fixture.go:28:6 flow_param_call__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_param_call__generic_apply(f func(int) int, n int) int {rt.P("fixture.go:34:6 flow_param_call__generic_apply")
	return f(n)
}

func flow_param_call__generic() {rt.P("fixture.go:38:6 flow_param_call__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:44:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:49:7 func-lit")
		return n
	}
	r := flow_param_call__generic_apply(f, x)
	return r
}

func flow_param_call__closure_apply(f func(int) int, n int) int {rt.P("fixture.go:56:6 flow_param_call__closure_apply")
	return f(n)
}

func flow_param_call__closure() {rt.P("fixture.go:60:6 flow_param_call__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:62:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		f := func(n int) int {rt.P("fixture.go:66:8 func-lit")
			return n
		}
		r := flow_param_call__closure_apply(f, x)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_param_call__iface_apply(f func(int) int, n int) int {rt.P("fixture.go:76:6 flow_param_call__iface_apply")
	return f(n)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:84:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:88:7 func-lit")
		return n
	}
	r := flow_param_call__iface_apply(f, x)
	return r
}

func flow_param_call__iface() {rt.P("fixture.go:95:6 flow_param_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_param_call__field_apply(f func(int) int, n int) int {rt.P("fixture.go:102:6 flow_param_call__field_apply")
	return f(n)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:108:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:112:7 func-lit")
		return n
	}
	r := flow_param_call__field_apply(f, x)
	ctxB.f = r
}

func flow_param_call__field() {rt.P("fixture.go:119:6 flow_param_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_param_call__elem_apply(f func(int) int, n int) int {rt.P("fixture.go:127:6 flow_param_call__elem_apply")
	return f(n)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:131:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:135:7 func-lit")
		return n
	}
	r := flow_param_call__elem_apply(f, x)
	return []int{r}
}

func flow_param_call__elem() {rt.P("fixture.go:142:6 flow_param_call__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_param_call__ref_apply(f func(int) int, n int) int {rt.P("fixture.go:149:6 flow_param_call__ref_apply")
	return f(n)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:153:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:157:7 func-lit")
		return n
	}
	r := flow_param_call__ref_apply(f, x)
	*ctxO = r
}

func flow_param_call__ref() {rt.P("fixture.go:164:6 flow_param_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_apply(f func(int) int, n int) int {rt.P("fixture.go:172:6 ctrl_1__call_apply")
	return f(n)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:176:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:180:7 func-lit")
		return n
	}
	r := ctrl_1__call_apply(f, x)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:187:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_apply(f func(int) int, n int) int {rt.P("fixture.go:193:6 ctrl_1__generic_apply")
	return f(n)
}

func ctrl_1__generic() {rt.P("fixture.go:197:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:203:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:208:7 func-lit")
		return n
	}
	r := ctrl_1__generic_apply(f, x)
	return r
}

func ctrl_1__closure_apply(f func(int) int, n int) int {rt.P("fixture.go:215:6 ctrl_1__closure_apply")
	return f(n)
}

func ctrl_1__closure() {rt.P("fixture.go:219:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:221:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		f := func(n int) int {rt.P("fixture.go:225:8 func-lit")
			return n
		}
		r := ctrl_1__closure_apply(f, x)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_apply(f func(int) int, n int) int {rt.P("fixture.go:235:6 ctrl_1__iface_apply")
	return f(n)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:243:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:247:7 func-lit")
		return n
	}
	r := ctrl_1__iface_apply(f, x)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:254:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_apply(f func(int) int, n int) int {rt.P("fixture.go:261:6 ctrl_1__field_apply")
	return f(n)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:267:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:271:7 func-lit")
		return n
	}
	r := ctrl_1__field_apply(f, x)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:278:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_apply(f func(int) int, n int) int {rt.P("fixture.go:286:6 ctrl_1__elem_apply")
	return f(n)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:290:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:294:7 func-lit")
		return n
	}
	r := ctrl_1__elem_apply(f, x)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:301:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_apply(f func(int) int, n int) int {rt.P("fixture.go:308:6 ctrl_1__ref_apply")
	return f(n)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:312:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:316:7 func-lit")
		return n
	}
	r := ctrl_1__ref_apply(f, x)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:323:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_param_call__call": flow_param_call__call,
	"flow_param_call__generic": flow_param_call__generic,
	"flow_param_call__closure": flow_param_call__closure,
	"flow_param_call__iface": flow_param_call__iface,
	"flow_param_call__field": flow_param_call__field,
	"flow_param_call__elem": flow_param_call__elem,
	"flow_param_call__ref": flow_param_call__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
