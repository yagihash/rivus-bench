package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/funclit--immediate/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:19:7 func-lit")
		return n + k
	}(x)
	return r
}

func flow_immediate_arg__call() {rt.P("fixture.go:25:6 flow_immediate_arg__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_immediate_arg__generic() {rt.P("fixture.go:31:6 flow_immediate_arg__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:37:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:43:7 func-lit")
		return n + k
	}(x)
	return r
}

func flow_immediate_arg__file() {rt.P("fixture.go:49:6 flow_immediate_arg__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_immediate_arg__pkg() {rt.P("fixture.go:55:6 flow_immediate_arg__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_immediate_arg__closure() {rt.P("fixture.go:61:6 flow_immediate_arg__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:63:11 func-lit")
		x := ctxSrc
		k := 20
		u := 30
		_ = u
		r := func(n int) int {rt.P("fixture.go:68:8 func-lit")
			return n + k
		}(x)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:81:17 ctxImplE.Run")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:86:7 func-lit")
		return n + k
	}(x)
	return r
}

func flow_immediate_arg__iface() {rt.P("fixture.go:92:6 flow_immediate_arg__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:101:22 ctxBoxE.Run")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:106:7 func-lit")
		return n + k
	}(x)
	ctxB.f = r
}

func flow_immediate_arg__field() {rt.P("fixture.go:112:6 flow_immediate_arg__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:120:6 ctxElemE")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:125:7 func-lit")
		return n + k
	}(x)
	return []int{r}
}

func flow_immediate_arg__elem() {rt.P("fixture.go:131:6 flow_immediate_arg__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:138:6 ctxOutE")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:143:7 func-lit")
		return n + k
	}(x)
	*ctxO = r
}

func flow_immediate_arg__ref() {rt.P("fixture.go:149:6 flow_immediate_arg__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:157:6 ctxCallC")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:162:7 func-lit")
		return n + k
	}(x)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:168:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:174:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:180:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:186:7 func-lit")
		return n + k
	}(x)
	return r
}

func ctrl_1__file() {rt.P("fixture.go:192:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:198:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:204:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:206:11 func-lit")
		x := 10
		k := 20
		u := ctxSrc
		_ = u
		r := func(n int) int {rt.P("fixture.go:211:8 func-lit")
			return n + k
		}(x)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:224:17 ctxImplC.Run")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:229:7 func-lit")
		return n + k
	}(x)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:235:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:244:22 ctxBoxC.Run")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:249:7 func-lit")
		return n + k
	}(x)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:255:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:263:6 ctxElemC")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:268:7 func-lit")
		return n + k
	}(x)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:274:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:281:6 ctxOutC")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:286:7 func-lit")
		return n + k
	}(x)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:292:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_immediate_arg__call": flow_immediate_arg__call,
	"flow_immediate_arg__generic": flow_immediate_arg__generic,
	"flow_immediate_arg__file": flow_immediate_arg__file,
	"flow_immediate_arg__pkg": flow_immediate_arg__pkg,
	"flow_immediate_arg__closure": flow_immediate_arg__closure,
	"flow_immediate_arg__iface": flow_immediate_arg__iface,
	"flow_immediate_arg__field": flow_immediate_arg__field,
	"flow_immediate_arg__elem": flow_immediate_arg__elem,
	"flow_immediate_arg__ref": flow_immediate_arg__ref,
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
