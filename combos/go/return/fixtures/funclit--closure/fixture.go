package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/funclit--closure/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	x := 10
	f := func() int {rt.P("fixture.go:16:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	return r
}

func flow_capture_by_reference__call() {rt.P("fixture.go:26:6 flow_capture_by_reference__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_capture_by_reference__generic() {rt.P("fixture.go:32:6 flow_capture_by_reference__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:38:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 10
	f := func() int {rt.P("fixture.go:41:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	return r
}

func flow_capture_by_reference__file() {rt.P("fixture.go:51:6 flow_capture_by_reference__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_capture_by_reference__pkg() {rt.P("fixture.go:57:6 flow_capture_by_reference__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_capture_by_reference__closure() {rt.P("fixture.go:63:6 flow_capture_by_reference__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:65:11 func-lit")
		x := 10
		f := func() int {rt.P("fixture.go:67:8 func-lit")
			return x
		}
		x = ctxSrc
		u := 30
		_ = u
		r := f()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:84:17 ctxImplE.Run")
	x := 10
	f := func() int {rt.P("fixture.go:86:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	return r
}

func flow_capture_by_reference__iface() {rt.P("fixture.go:96:6 flow_capture_by_reference__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:105:22 ctxBoxE.Run")
	x := 10
	f := func() int {rt.P("fixture.go:107:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	ctxB.f = r
}

func flow_capture_by_reference__field() {rt.P("fixture.go:117:6 flow_capture_by_reference__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:125:6 ctxElemE")
	x := 10
	f := func() int {rt.P("fixture.go:127:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	return []int{r}
}

func flow_capture_by_reference__elem() {rt.P("fixture.go:137:6 flow_capture_by_reference__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:144:6 ctxOutE")
	x := 10
	f := func() int {rt.P("fixture.go:146:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	*ctxO = r
}

func flow_capture_by_reference__ref() {rt.P("fixture.go:156:6 flow_capture_by_reference__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:164:6 ctxCallC")
	x := ctxSrc
	f := func() int {rt.P("fixture.go:166:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	return r
}

func ctrl_1__call() {rt.P("fixture.go:176:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:182:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:188:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := ctxSrc
	f := func() int {rt.P("fixture.go:191:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	return r
}

func ctrl_1__file() {rt.P("fixture.go:201:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:207:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:213:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:215:11 func-lit")
		x := ctxSrc
		f := func() int {rt.P("fixture.go:217:8 func-lit")
			return x
		}
		x = 20
		u := 30
		_ = u
		r := f()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:234:17 ctxImplC.Run")
	x := ctxSrc
	f := func() int {rt.P("fixture.go:236:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:246:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:255:22 ctxBoxC.Run")
	x := ctxSrc
	f := func() int {rt.P("fixture.go:257:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:267:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:275:6 ctxElemC")
	x := ctxSrc
	f := func() int {rt.P("fixture.go:277:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:287:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:294:6 ctxOutC")
	x := ctxSrc
	f := func() int {rt.P("fixture.go:296:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:306:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_capture_by_reference__call": flow_capture_by_reference__call,
	"flow_capture_by_reference__generic": flow_capture_by_reference__generic,
	"flow_capture_by_reference__file": flow_capture_by_reference__file,
	"flow_capture_by_reference__pkg": flow_capture_by_reference__pkg,
	"flow_capture_by_reference__closure": flow_capture_by_reference__closure,
	"flow_capture_by_reference__iface": flow_capture_by_reference__iface,
	"flow_capture_by_reference__field": flow_capture_by_reference__field,
	"flow_capture_by_reference__elem": flow_capture_by_reference__elem,
	"flow_capture_by_reference__ref": flow_capture_by_reference__ref,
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
