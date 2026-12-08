package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/assignstmt--assign/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func flow_assign_keep__call() {rt.P("fixture.go:30:6 flow_assign_keep__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_assign_keep__generic() {rt.P("fixture.go:35:6 flow_assign_keep__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:40:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func flow_assign_keep__file() {rt.P("fixture.go:57:6 flow_assign_keep__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_assign_keep__pkg() {rt.P("fixture.go:62:6 flow_assign_keep__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_assign_keep__closure() {rt.P("fixture.go:67:6 flow_assign_keep__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:69:11 func-lit")
		x := ctxSrc
		y := 20
		z := 30
		u := 40
		_ = u
		p := &x
		if rt.D() {
			x = y
		}
		if rt.D() {
			*p = z
		}
		sink(x)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:91:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func flow_assign_keep__iface() {rt.P("fixture.go:107:6 flow_assign_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_assign_keep__field() {rt.P("fixture.go:115:6 flow_assign_keep__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func flow_assign_keep__elem() {rt.P("fixture.go:135:6 flow_assign_keep__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:154:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_assign_keep__ref() {rt.P("fixture.go:158:6 flow_assign_keep__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:178:6 ctxCallC")
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func ctrl_1__call() {rt.P("fixture.go:194:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:199:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:204:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func ctrl_1__file() {rt.P("fixture.go:221:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:226:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:231:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:233:11 func-lit")
		x := 10
		y := 20
		z := 30
		u := ctxSrc
		_ = u
		p := &x
		if rt.D() {
			x = y
		}
		if rt.D() {
			*p = z
		}
		sink(x)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:255:17 ctxImplC.Run")
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func ctrl_1__iface() {rt.P("fixture.go:271:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:279:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func ctrl_1__elem() {rt.P("fixture.go:299:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:318:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:322:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sink(x)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:342:6 ctxCallSE")
	x := "c10"
	y := ctxSrc
	z := "c30"
	u := "c40"
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func flow_assign_copy_string__call() {rt.P("fixture.go:358:6 flow_assign_copy_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_assign_copy_string__generic() {rt.P("fixture.go:363:6 flow_assign_copy_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:368:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := "c10"
	y := ctxSrc
	z := "c30"
	u := "c40"
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func flow_assign_copy_string__file() {rt.P("fixture.go:385:6 flow_assign_copy_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_assign_copy_string__pkg() {rt.P("fixture.go:390:6 flow_assign_copy_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_assign_copy_string__closure() {rt.P("fixture.go:395:6 flow_assign_copy_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:397:11 func-lit")
		x := "c10"
		y := ctxSrc
		z := "c30"
		u := "c40"
		_ = u
		p := &x
		if rt.D() {
			x = y
		}
		if rt.D() {
			*p = z
		}
		sinkString(x)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:419:18 ctxImplSE.Run")
	x := "c10"
	y := ctxSrc
	z := "c30"
	u := "c40"
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func flow_assign_copy_string__iface() {rt.P("fixture.go:435:6 flow_assign_copy_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_assign_copy_string__field() {rt.P("fixture.go:443:6 flow_assign_copy_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	y := ctxSrc
	z := "c30"
	u := "c40"
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func flow_assign_copy_string__elem() {rt.P("fixture.go:463:6 flow_assign_copy_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	y := ctxSrc
	z := "c30"
	u := "c40"
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:482:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_assign_copy_string__ref() {rt.P("fixture.go:486:6 flow_assign_copy_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	y := ctxSrc
	z := "c30"
	u := "c40"
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:506:6 ctxCallSC")
	x := "c10"
	y := "c20"
	z := "c30"
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func ctrl_2__call() {rt.P("fixture.go:522:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:527:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:532:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	y := "c20"
	z := "c30"
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func ctrl_2__file() {rt.P("fixture.go:549:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:554:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:559:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:561:11 func-lit")
		x := "c10"
		y := "c20"
		z := "c30"
		u := ctxSrc
		_ = u
		p := &x
		if rt.D() {
			x = y
		}
		if rt.D() {
			*p = z
		}
		sinkString(x)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:583:18 ctxImplSC.Run")
	x := "c10"
	y := "c20"
	z := "c30"
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func ctrl_2__iface() {rt.P("fixture.go:599:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:607:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	y := "c20"
	z := "c30"
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func ctrl_2__elem() {rt.P("fixture.go:627:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	y := "c20"
	z := "c30"
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:646:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:650:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	y := "c20"
	z := "c30"
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_assign_keep__call": flow_assign_keep__call,
	"flow_assign_keep__generic": flow_assign_keep__generic,
	"flow_assign_keep__file": flow_assign_keep__file,
	"flow_assign_keep__pkg": flow_assign_keep__pkg,
	"flow_assign_keep__closure": flow_assign_keep__closure,
	"flow_assign_keep__iface": flow_assign_keep__iface,
	"flow_assign_keep__field": flow_assign_keep__field,
	"flow_assign_keep__elem": flow_assign_keep__elem,
	"flow_assign_keep__ref": flow_assign_keep__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_assign_copy_string__call": flow_assign_copy_string__call,
	"flow_assign_copy_string__generic": flow_assign_copy_string__generic,
	"flow_assign_copy_string__file": flow_assign_copy_string__file,
	"flow_assign_copy_string__pkg": flow_assign_copy_string__pkg,
	"flow_assign_copy_string__closure": flow_assign_copy_string__closure,
	"flow_assign_copy_string__iface": flow_assign_copy_string__iface,
	"flow_assign_copy_string__field": flow_assign_copy_string__field,
	"flow_assign_copy_string__elem": flow_assign_copy_string__elem,
	"flow_assign_copy_string__ref": flow_assign_copy_string__ref,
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
