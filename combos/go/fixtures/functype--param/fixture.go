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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:17:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:21:7 func-lit")
		return n
	}
	r := flow_param_call__call_apply(f, x)
	sink(r)
}

func flow_param_call__call() {rt.P("fixture.go:28:6 flow_param_call__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_param_call__generic_apply(f func(int) int, n int) int {rt.P("fixture.go:33:6 flow_param_call__generic_apply")
	return f(n)
}

func flow_param_call__generic() {rt.P("fixture.go:37:6 flow_param_call__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:42:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:47:7 func-lit")
		return n
	}
	r := flow_param_call__generic_apply(f, x)
	sink(r)
}

func flow_param_call__closure_apply(f func(int) int, n int) int {rt.P("fixture.go:54:6 flow_param_call__closure_apply")
	return f(n)
}

func flow_param_call__closure() {rt.P("fixture.go:58:6 flow_param_call__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:60:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		f := func(n int) int {rt.P("fixture.go:64:8 func-lit")
			return n
		}
		r := flow_param_call__closure_apply(f, x)
		sink(r)
	}
	ctxCl()
}

func flow_param_call__iface_apply(f func(int) int, n int) int {rt.P("fixture.go:73:6 flow_param_call__iface_apply")
	return f(n)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:81:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:85:7 func-lit")
		return n
	}
	r := flow_param_call__iface_apply(f, x)
	sink(r)
}

func flow_param_call__iface() {rt.P("fixture.go:92:6 flow_param_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_param_call__field_apply(f func(int) int, n int) int {rt.P("fixture.go:98:6 flow_param_call__field_apply")
	return f(n)
}

type ctxBoxE struct{ f int }

func flow_param_call__field() {rt.P("fixture.go:104:6 flow_param_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:112:7 func-lit")
		return n
	}
	r := flow_param_call__field_apply(f, x)
	sink(r)
}

func flow_param_call__elem_apply(f func(int) int, n int) int {rt.P("fixture.go:119:6 flow_param_call__elem_apply")
	return f(n)
}

func flow_param_call__elem() {rt.P("fixture.go:123:6 flow_param_call__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:130:7 func-lit")
		return n
	}
	r := flow_param_call__elem_apply(f, x)
	sink(r)
}

func flow_param_call__ref_apply(f func(int) int, n int) int {rt.P("fixture.go:137:6 flow_param_call__ref_apply")
	return f(n)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:141:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_param_call__ref() {rt.P("fixture.go:145:6 flow_param_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:153:7 func-lit")
		return n
	}
	r := flow_param_call__ref_apply(f, x)
	sink(r)
}

func ctrl_1__call_apply(f func(int) int, n int) int {rt.P("fixture.go:160:6 ctrl_1__call_apply")
	return f(n)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:164:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:168:7 func-lit")
		return n
	}
	r := ctrl_1__call_apply(f, x)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:175:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_apply(f func(int) int, n int) int {rt.P("fixture.go:180:6 ctrl_1__generic_apply")
	return f(n)
}

func ctrl_1__generic() {rt.P("fixture.go:184:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:189:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:194:7 func-lit")
		return n
	}
	r := ctrl_1__generic_apply(f, x)
	sink(r)
}

func ctrl_1__closure_apply(f func(int) int, n int) int {rt.P("fixture.go:201:6 ctrl_1__closure_apply")
	return f(n)
}

func ctrl_1__closure() {rt.P("fixture.go:205:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:207:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		f := func(n int) int {rt.P("fixture.go:211:8 func-lit")
			return n
		}
		r := ctrl_1__closure_apply(f, x)
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_apply(f func(int) int, n int) int {rt.P("fixture.go:220:6 ctrl_1__iface_apply")
	return f(n)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:228:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:232:7 func-lit")
		return n
	}
	r := ctrl_1__iface_apply(f, x)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:239:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_apply(f func(int) int, n int) int {rt.P("fixture.go:245:6 ctrl_1__field_apply")
	return f(n)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:251:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:259:7 func-lit")
		return n
	}
	r := ctrl_1__field_apply(f, x)
	sink(r)
}

func ctrl_1__elem_apply(f func(int) int, n int) int {rt.P("fixture.go:266:6 ctrl_1__elem_apply")
	return f(n)
}

func ctrl_1__elem() {rt.P("fixture.go:270:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:277:7 func-lit")
		return n
	}
	r := ctrl_1__elem_apply(f, x)
	sink(r)
}

func ctrl_1__ref_apply(f func(int) int, n int) int {rt.P("fixture.go:284:6 ctrl_1__ref_apply")
	return f(n)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:288:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:292:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:300:7 func-lit")
		return n
	}
	r := ctrl_1__ref_apply(f, x)
	sink(r)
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
