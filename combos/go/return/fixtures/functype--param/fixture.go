package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/functype--param/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_param_call__call_apply(f func(int) int, n int) int {rt.P("fixture.go:14:6 flow_param_call__call_apply")
	return f(n)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:18:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:22:7 func-lit")
		return n
	}
	r := flow_param_call__call_apply(f, x)
	return r
}

func flow_param_call__call() {rt.P("fixture.go:29:6 flow_param_call__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_param_call__generic_apply(f func(int) int, n int) int {rt.P("fixture.go:35:6 flow_param_call__generic_apply")
	return f(n)
}

func flow_param_call__generic() {rt.P("fixture.go:39:6 flow_param_call__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:45:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:50:7 func-lit")
		return n
	}
	r := flow_param_call__generic_apply(f, x)
	return r
}

func flow_param_call__file_apply(f func(int) int, n int) int {rt.P("fixture.go:57:6 flow_param_call__file_apply")
	return f(n)
}

func flow_param_call__file() {rt.P("fixture.go:61:6 flow_param_call__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_param_call__pkg() {rt.P("fixture.go:67:6 flow_param_call__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_param_call__closure_apply(f func(int) int, n int) int {rt.P("fixture.go:73:6 flow_param_call__closure_apply")
	return f(n)
}

func flow_param_call__closure() {rt.P("fixture.go:77:6 flow_param_call__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:79:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		f := func(n int) int {rt.P("fixture.go:83:8 func-lit")
			return n
		}
		r := flow_param_call__closure_apply(f, x)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_param_call__iface_apply(f func(int) int, n int) int {rt.P("fixture.go:93:6 flow_param_call__iface_apply")
	return f(n)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:101:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:105:7 func-lit")
		return n
	}
	r := flow_param_call__iface_apply(f, x)
	return r
}

func flow_param_call__iface() {rt.P("fixture.go:112:6 flow_param_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_param_call__field_apply(f func(int) int, n int) int {rt.P("fixture.go:119:6 flow_param_call__field_apply")
	return f(n)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:125:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:129:7 func-lit")
		return n
	}
	r := flow_param_call__field_apply(f, x)
	ctxB.f = r
}

func flow_param_call__field() {rt.P("fixture.go:136:6 flow_param_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_param_call__elem_apply(f func(int) int, n int) int {rt.P("fixture.go:144:6 flow_param_call__elem_apply")
	return f(n)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:148:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:152:7 func-lit")
		return n
	}
	r := flow_param_call__elem_apply(f, x)
	return []int{r}
}

func flow_param_call__elem() {rt.P("fixture.go:159:6 flow_param_call__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_param_call__ref_apply(f func(int) int, n int) int {rt.P("fixture.go:166:6 flow_param_call__ref_apply")
	return f(n)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:170:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:174:7 func-lit")
		return n
	}
	r := flow_param_call__ref_apply(f, x)
	*ctxO = r
}

func flow_param_call__ref() {rt.P("fixture.go:181:6 flow_param_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_apply(f func(int) int, n int) int {rt.P("fixture.go:189:6 ctrl_1__call_apply")
	return f(n)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:193:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:197:7 func-lit")
		return n
	}
	r := ctrl_1__call_apply(f, x)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:204:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_apply(f func(int) int, n int) int {rt.P("fixture.go:210:6 ctrl_1__generic_apply")
	return f(n)
}

func ctrl_1__generic() {rt.P("fixture.go:214:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:220:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:225:7 func-lit")
		return n
	}
	r := ctrl_1__generic_apply(f, x)
	return r
}

func ctrl_1__file_apply(f func(int) int, n int) int {rt.P("fixture.go:232:6 ctrl_1__file_apply")
	return f(n)
}

func ctrl_1__file() {rt.P("fixture.go:236:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:242:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure_apply(f func(int) int, n int) int {rt.P("fixture.go:248:6 ctrl_1__closure_apply")
	return f(n)
}

func ctrl_1__closure() {rt.P("fixture.go:252:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:254:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		f := func(n int) int {rt.P("fixture.go:258:8 func-lit")
			return n
		}
		r := ctrl_1__closure_apply(f, x)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_apply(f func(int) int, n int) int {rt.P("fixture.go:268:6 ctrl_1__iface_apply")
	return f(n)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:276:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:280:7 func-lit")
		return n
	}
	r := ctrl_1__iface_apply(f, x)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:287:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_apply(f func(int) int, n int) int {rt.P("fixture.go:294:6 ctrl_1__field_apply")
	return f(n)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:300:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:304:7 func-lit")
		return n
	}
	r := ctrl_1__field_apply(f, x)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:311:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_apply(f func(int) int, n int) int {rt.P("fixture.go:319:6 ctrl_1__elem_apply")
	return f(n)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:323:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:327:7 func-lit")
		return n
	}
	r := ctrl_1__elem_apply(f, x)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:334:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_apply(f func(int) int, n int) int {rt.P("fixture.go:341:6 ctrl_1__ref_apply")
	return f(n)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:345:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:349:7 func-lit")
		return n
	}
	r := ctrl_1__ref_apply(f, x)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:356:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_param_call__call": flow_param_call__call,
	"flow_param_call__generic": flow_param_call__generic,
	"flow_param_call__file": flow_param_call__file,
	"flow_param_call__pkg": flow_param_call__pkg,
	"flow_param_call__closure": flow_param_call__closure,
	"flow_param_call__iface": flow_param_call__iface,
	"flow_param_call__field": flow_param_call__field,
	"flow_param_call__elem": flow_param_call__elem,
	"flow_param_call__ref": flow_param_call__ref,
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
