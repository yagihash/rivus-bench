package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/sendstmt--func-value/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	k := ctxSrc
	f := func() int {rt.P("fixture.go:16:7 func-lit")
		return k
	}
	u := 20
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	return r
}

func flow_func_captured__call() {rt.P("fixture.go:28:6 flow_func_captured__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_func_captured__generic() {rt.P("fixture.go:34:6 flow_func_captured__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:40:6 ctxGenE")
	ctxSrc := int(ctxP)
	k := ctxSrc
	f := func() int {rt.P("fixture.go:43:7 func-lit")
		return k
	}
	u := 20
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	return r
}

func flow_func_captured__file() {rt.P("fixture.go:55:6 flow_func_captured__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_func_captured__pkg() {rt.P("fixture.go:61:6 flow_func_captured__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_func_captured__closure() {rt.P("fixture.go:67:6 flow_func_captured__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:69:11 func-lit")
		k := ctxSrc
		f := func() int {rt.P("fixture.go:71:8 func-lit")
			return k
		}
		u := 20
		_ = u
		ch := make(chan func() int, 1)
		ch <- f
		g := <-ch
		r := g()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:90:17 ctxImplE.Run")
	k := ctxSrc
	f := func() int {rt.P("fixture.go:92:7 func-lit")
		return k
	}
	u := 20
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	return r
}

func flow_func_captured__iface() {rt.P("fixture.go:104:6 flow_func_captured__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:113:22 ctxBoxE.Run")
	k := ctxSrc
	f := func() int {rt.P("fixture.go:115:7 func-lit")
		return k
	}
	u := 20
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	ctxB.f = r
}

func flow_func_captured__field() {rt.P("fixture.go:127:6 flow_func_captured__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:135:6 ctxElemE")
	k := ctxSrc
	f := func() int {rt.P("fixture.go:137:7 func-lit")
		return k
	}
	u := 20
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	return []int{r}
}

func flow_func_captured__elem() {rt.P("fixture.go:149:6 flow_func_captured__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:156:6 ctxOutE")
	k := ctxSrc
	f := func() int {rt.P("fixture.go:158:7 func-lit")
		return k
	}
	u := 20
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	*ctxO = r
}

func flow_func_captured__ref() {rt.P("fixture.go:170:6 flow_func_captured__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:178:6 ctxCallC")
	k := 10
	f := func() int {rt.P("fixture.go:180:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	return r
}

func ctrl_1__call() {rt.P("fixture.go:192:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:198:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:204:6 ctxGenC")
	ctxSrc := int(ctxP)
	k := 10
	f := func() int {rt.P("fixture.go:207:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	return r
}

func ctrl_1__file() {rt.P("fixture.go:219:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:225:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:231:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:233:11 func-lit")
		k := 10
		f := func() int {rt.P("fixture.go:235:8 func-lit")
			return k
		}
		u := ctxSrc
		_ = u
		ch := make(chan func() int, 1)
		ch <- f
		g := <-ch
		r := g()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:254:17 ctxImplC.Run")
	k := 10
	f := func() int {rt.P("fixture.go:256:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:268:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:277:22 ctxBoxC.Run")
	k := 10
	f := func() int {rt.P("fixture.go:279:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:291:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:299:6 ctxElemC")
	k := 10
	f := func() int {rt.P("fixture.go:301:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:313:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:320:6 ctxOutC")
	k := 10
	f := func() int {rt.P("fixture.go:322:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:334:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_func_captured__call": flow_func_captured__call,
	"flow_func_captured__generic": flow_func_captured__generic,
	"flow_func_captured__file": flow_func_captured__file,
	"flow_func_captured__pkg": flow_func_captured__pkg,
	"flow_func_captured__closure": flow_func_captured__closure,
	"flow_func_captured__iface": flow_func_captured__iface,
	"flow_func_captured__field": flow_func_captured__field,
	"flow_func_captured__elem": flow_func_captured__elem,
	"flow_func_captured__ref": flow_func_captured__ref,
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
