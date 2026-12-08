package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/assignstmt--define/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func flow_define_old__call() {rt.P("fixture.go:32:6 flow_define_old__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_define_old__generic() {rt.P("fixture.go:37:6 flow_define_old__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:42:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func flow_define_old__file() {rt.P("fixture.go:61:6 flow_define_old__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_define_old__pkg() {rt.P("fixture.go:66:6 flow_define_old__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_define_old__closure() {rt.P("fixture.go:71:6 flow_define_old__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:73:11 func-lit")
		a := ctxSrc
		x := 40
		if rt.D() {
			x := 20
			_ = x
		}
		b, a := a, 30
		r := x
		if rt.D() {
			r = b
		}
		if rt.D() {
			r = a
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:97:17 ctxImplE.Run")
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func flow_define_old__iface() {rt.P("fixture.go:115:6 flow_define_old__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_define_old__field() {rt.P("fixture.go:123:6 flow_define_old__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func flow_define_old__elem() {rt.P("fixture.go:145:6 flow_define_old__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:166:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_define_old__ref() {rt.P("fixture.go:170:6 flow_define_old__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:192:6 ctxCallC")
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:210:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:215:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:220:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:239:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:244:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:249:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:251:11 func-lit")
		a := 10
		x := 40
		if rt.D() {
			x := ctxSrc
			_ = x
		}
		b, a := a, 30
		r := x
		if rt.D() {
			r = b
		}
		if rt.D() {
			r = a
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:275:17 ctxImplC.Run")
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:293:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:301:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:323:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:344:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:348:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:370:6 ctxCallSE")
	a := ctxSrc
	x := "c40"
	if rt.D() {
		x := "c20"
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func flow_define_old_string__call() {rt.P("fixture.go:388:6 flow_define_old_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_define_old_string__generic() {rt.P("fixture.go:393:6 flow_define_old_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:398:6 ctxGenSE")
	ctxSrc := string(ctxP)
	a := ctxSrc
	x := "c40"
	if rt.D() {
		x := "c20"
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func flow_define_old_string__file() {rt.P("fixture.go:417:6 flow_define_old_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_define_old_string__pkg() {rt.P("fixture.go:422:6 flow_define_old_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_define_old_string__closure() {rt.P("fixture.go:427:6 flow_define_old_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:429:11 func-lit")
		a := ctxSrc
		x := "c40"
		if rt.D() {
			x := "c20"
			_ = x
		}
		b, a := a, "c30"
		r := x
		if rt.D() {
			r = b
		}
		if rt.D() {
			r = a
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:453:18 ctxImplSE.Run")
	a := ctxSrc
	x := "c40"
	if rt.D() {
		x := "c20"
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func flow_define_old_string__iface() {rt.P("fixture.go:471:6 flow_define_old_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_define_old_string__field() {rt.P("fixture.go:479:6 flow_define_old_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	x := "c40"
	if rt.D() {
		x := "c20"
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func flow_define_old_string__elem() {rt.P("fixture.go:501:6 flow_define_old_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	x := "c40"
	if rt.D() {
		x := "c20"
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:522:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_define_old_string__ref() {rt.P("fixture.go:526:6 flow_define_old_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	x := "c40"
	if rt.D() {
		x := "c20"
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:548:6 ctxCallSC")
	a := "c10"
	x := "c40"
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:566:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:571:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:576:6 ctxGenSC")
	ctxSrc := string(ctxP)
	a := "c10"
	x := "c40"
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:595:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:600:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:605:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:607:11 func-lit")
		a := "c10"
		x := "c40"
		if rt.D() {
			x := ctxSrc
			_ = x
		}
		b, a := a, "c30"
		r := x
		if rt.D() {
			r = b
		}
		if rt.D() {
			r = a
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:631:18 ctxImplSC.Run")
	a := "c10"
	x := "c40"
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:649:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:657:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := "c10"
	x := "c40"
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:679:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	a := "c10"
	x := "c40"
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:700:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:704:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := "c10"
	x := "c40"
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, "c30"
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_define_old__call": flow_define_old__call,
	"flow_define_old__generic": flow_define_old__generic,
	"flow_define_old__file": flow_define_old__file,
	"flow_define_old__pkg": flow_define_old__pkg,
	"flow_define_old__closure": flow_define_old__closure,
	"flow_define_old__iface": flow_define_old__iface,
	"flow_define_old__field": flow_define_old__field,
	"flow_define_old__elem": flow_define_old__elem,
	"flow_define_old__ref": flow_define_old__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_define_old_string__call": flow_define_old_string__call,
	"flow_define_old_string__generic": flow_define_old_string__generic,
	"flow_define_old_string__file": flow_define_old_string__file,
	"flow_define_old_string__pkg": flow_define_old_string__pkg,
	"flow_define_old_string__closure": flow_define_old_string__closure,
	"flow_define_old_string__iface": flow_define_old_string__iface,
	"flow_define_old_string__field": flow_define_old_string__field,
	"flow_define_old_string__elem": flow_define_old_string__elem,
	"flow_define_old_string__ref": flow_define_old_string__ref,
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
