package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/forstmt--bare/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func flow_body__call() {rt.P("fixture.go:31:6 flow_body__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_body__generic() {rt.P("fixture.go:36:6 flow_body__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:41:6 ctxGenE")
	ctxSrc := int(ctxP)
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func flow_body__file() {rt.P("fixture.go:59:6 flow_body__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_body__pkg() {rt.P("fixture.go:64:6 flow_body__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_body__closure() {rt.P("fixture.go:69:6 flow_body__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:71:11 func-lit")
		n := 30 & 3
		r := 20
		a := ctxSrc
		u := 40
		_ = u
		k := 0
		for {
			if k >= n || rt.D() {
				break
			}
			r = a
			k++
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:94:17 ctxImplE.Run")
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func flow_body__iface() {rt.P("fixture.go:111:6 flow_body__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_body__field() {rt.P("fixture.go:119:6 flow_body__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func flow_body__elem() {rt.P("fixture.go:140:6 flow_body__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:160:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_body__ref() {rt.P("fixture.go:164:6 flow_body__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:185:6 ctxCallI")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func flow_count__call() {rt.P("fixture.go:202:6 flow_count__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_count__generic() {rt.P("fixture.go:207:6 flow_count__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:212:6 ctxGenI")
	ctxSrc := int(ctxP)
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func flow_count__file() {rt.P("fixture.go:230:6 flow_count__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_count__pkg() {rt.P("fixture.go:235:6 flow_count__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_count__closure() {rt.P("fixture.go:240:6 flow_count__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:242:11 func-lit")
		n := ctxSrc & 3
		r := 20
		a := 10
		u := 40
		_ = u
		k := 0
		for {
			if k >= n || rt.D() {
				break
			}
			r = a
			k++
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:265:17 ctxImplI.Run")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func flow_count__iface() {rt.P("fixture.go:282:6 flow_count__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_count__field() {rt.P("fixture.go:290:6 flow_count__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func flow_count__elem() {rt.P("fixture.go:311:6 flow_count__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:331:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_count__ref() {rt.P("fixture.go:335:6 flow_count__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:356:6 ctxCallC")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:373:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:378:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:383:6 ctxGenC")
	ctxSrc := int(ctxP)
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:401:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:406:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:411:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:413:11 func-lit")
		n := 30 & 3
		r := 20
		a := 10
		u := ctxSrc
		_ = u
		k := 0
		for {
			if k >= n || rt.D() {
				break
			}
			r = a
			k++
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:436:17 ctxImplC.Run")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:453:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:461:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:482:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:502:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:506:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:527:6 ctxCallSE")
	n := 30 & 3
	r := "c20"
	a := ctxSrc
	u := "c40"
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sinkString(r)
}

func flow_body_string__call() {rt.P("fixture.go:544:6 flow_body_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_body_string__generic() {rt.P("fixture.go:549:6 flow_body_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:554:6 ctxGenSE")
	ctxSrc := string(ctxP)
	n := 30 & 3
	r := "c20"
	a := ctxSrc
	u := "c40"
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sinkString(r)
}

func flow_body_string__file() {rt.P("fixture.go:572:6 flow_body_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_body_string__pkg() {rt.P("fixture.go:577:6 flow_body_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_body_string__closure() {rt.P("fixture.go:582:6 flow_body_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:584:11 func-lit")
		n := 30 & 3
		r := "c20"
		a := ctxSrc
		u := "c40"
		_ = u
		k := 0
		for {
			if k >= n || rt.D() {
				break
			}
			r = a
			k++
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:607:18 ctxImplSE.Run")
	n := 30 & 3
	r := "c20"
	a := ctxSrc
	u := "c40"
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sinkString(r)
}

func flow_body_string__iface() {rt.P("fixture.go:624:6 flow_body_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_body_string__field() {rt.P("fixture.go:632:6 flow_body_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	n := 30 & 3
	r := "c20"
	a := ctxSrc
	u := "c40"
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sinkString(r)
}

func flow_body_string__elem() {rt.P("fixture.go:653:6 flow_body_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	n := 30 & 3
	r := "c20"
	a := ctxSrc
	u := "c40"
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:673:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_body_string__ref() {rt.P("fixture.go:677:6 flow_body_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	n := 30 & 3
	r := "c20"
	a := ctxSrc
	u := "c40"
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:698:6 ctxCallSC")
	n := 30 & 3
	r := "c20"
	a := "c10"
	u := ctxSrc
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:715:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:720:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:725:6 ctxGenSC")
	ctxSrc := string(ctxP)
	n := 30 & 3
	r := "c20"
	a := "c10"
	u := ctxSrc
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:743:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:748:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:753:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:755:11 func-lit")
		n := 30 & 3
		r := "c20"
		a := "c10"
		u := ctxSrc
		_ = u
		k := 0
		for {
			if k >= n || rt.D() {
				break
			}
			r = a
			k++
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:778:18 ctxImplSC.Run")
	n := 30 & 3
	r := "c20"
	a := "c10"
	u := ctxSrc
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:795:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:803:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	n := 30 & 3
	r := "c20"
	a := "c10"
	u := ctxSrc
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:824:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	n := 30 & 3
	r := "c20"
	a := "c10"
	u := ctxSrc
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:844:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:848:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	n := 30 & 3
	r := "c20"
	a := "c10"
	u := ctxSrc
	_ = u
	k := 0
	for {
		if k >= n || rt.D() {
			break
		}
		r = a
		k++
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_body__call": flow_body__call,
	"flow_body__generic": flow_body__generic,
	"flow_body__file": flow_body__file,
	"flow_body__pkg": flow_body__pkg,
	"flow_body__closure": flow_body__closure,
	"flow_body__iface": flow_body__iface,
	"flow_body__field": flow_body__field,
	"flow_body__elem": flow_body__elem,
	"flow_body__ref": flow_body__ref,
	"flow_count__call": flow_count__call,
	"flow_count__generic": flow_count__generic,
	"flow_count__file": flow_count__file,
	"flow_count__pkg": flow_count__pkg,
	"flow_count__closure": flow_count__closure,
	"flow_count__iface": flow_count__iface,
	"flow_count__field": flow_count__field,
	"flow_count__elem": flow_count__elem,
	"flow_count__ref": flow_count__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_body_string__call": flow_body_string__call,
	"flow_body_string__generic": flow_body_string__generic,
	"flow_body_string__file": flow_body_string__file,
	"flow_body_string__pkg": flow_body_string__pkg,
	"flow_body_string__closure": flow_body_string__closure,
	"flow_body_string__iface": flow_body_string__iface,
	"flow_body_string__field": flow_body_string__field,
	"flow_body_string__elem": flow_body_string__elem,
	"flow_body_string__ref": flow_body_string__ref,
	"ctrl_2__call": ctrl_2__call,
	"ctrl_2__generic": ctrl_2__generic,
	"ctrl_2__file": ctrl_2__file,
	"ctrl_2__pkg": ctrl_2__pkg,
	"ctrl_2__closure": ctrl_2__closure,
	"ctrl_2__iface": ctrl_2__iface,
	"ctrl_2__field": ctrl_2__field,
	"ctrl_2__elem": ctrl_2__elem,
	"ctrl_2__ref": ctrl_2__ref,
}
