package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/branchstmt--break-label/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	a := ctxSrc
	m := 20
	c := 30
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func flow_label_break_taken__call() {rt.P("fixture.go:33:6 flow_label_break_taken__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_label_break_taken__generic() {rt.P("fixture.go:38:6 flow_label_break_taken__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:43:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	m := 20
	c := 30
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func flow_label_break_taken__file() {rt.P("fixture.go:63:6 flow_label_break_taken__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_label_break_taken__pkg() {rt.P("fixture.go:68:6 flow_label_break_taken__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_label_break_taken__closure() {rt.P("fixture.go:73:6 flow_label_break_taken__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:75:11 func-lit")
		a := ctxSrc
		m := 20
		c := 30
		u := 40
		_ = u
		r := 0
		outer:
		for i := 0; i < 2; i++ {
			r = a
			switch {
			case c >= 0 && rt.D():
				break outer
			}
			r = m
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:100:17 ctxImplE.Run")
	a := ctxSrc
	m := 20
	c := 30
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func flow_label_break_taken__iface() {rt.P("fixture.go:119:6 flow_label_break_taken__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_label_break_taken__field() {rt.P("fixture.go:127:6 flow_label_break_taken__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	m := 20
	c := 30
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func flow_label_break_taken__elem() {rt.P("fixture.go:150:6 flow_label_break_taken__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	m := 20
	c := 30
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:172:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_label_break_taken__ref() {rt.P("fixture.go:176:6 flow_label_break_taken__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	m := 20
	c := 30
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:199:6 ctxCallI")
	a := 10
	m := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func flow_label_break_cond__call() {rt.P("fixture.go:218:6 flow_label_break_cond__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_label_break_cond__generic() {rt.P("fixture.go:223:6 flow_label_break_cond__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:228:6 ctxGenI")
	ctxSrc := int(ctxP)
	a := 10
	m := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func flow_label_break_cond__file() {rt.P("fixture.go:248:6 flow_label_break_cond__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_label_break_cond__pkg() {rt.P("fixture.go:253:6 flow_label_break_cond__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_label_break_cond__closure() {rt.P("fixture.go:258:6 flow_label_break_cond__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:260:11 func-lit")
		a := 10
		m := 20
		c := ctxSrc
		u := 40
		_ = u
		r := 0
		outer:
		for i := 0; i < 2; i++ {
			r = a
			switch {
			case c >= 0 && rt.D():
				break outer
			}
			r = m
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:285:17 ctxImplI.Run")
	a := 10
	m := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func flow_label_break_cond__iface() {rt.P("fixture.go:304:6 flow_label_break_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_label_break_cond__field() {rt.P("fixture.go:312:6 flow_label_break_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := 10
	m := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func flow_label_break_cond__elem() {rt.P("fixture.go:335:6 flow_label_break_cond__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := 10
	m := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:357:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_label_break_cond__ref() {rt.P("fixture.go:361:6 flow_label_break_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := 10
	m := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:384:6 ctxCallC")
	a := 10
	m := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:403:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:408:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:413:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	m := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:433:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:438:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:443:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:445:11 func-lit")
		a := 10
		m := 20
		c := 30
		u := ctxSrc
		_ = u
		r := 0
		outer:
		for i := 0; i < 2; i++ {
			r = a
			switch {
			case c >= 0 && rt.D():
				break outer
			}
			r = m
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:470:17 ctxImplC.Run")
	a := 10
	m := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:489:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:497:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := 10
	m := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:520:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := 10
	m := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:542:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:546:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := 10
	m := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:569:6 ctxCallSE")
	a := ctxSrc
	m := "c20"
	c := 30
	u := "c40"
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

func flow_label_break_taken_string__call() {rt.P("fixture.go:588:6 flow_label_break_taken_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_label_break_taken_string__generic() {rt.P("fixture.go:593:6 flow_label_break_taken_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:598:6 ctxGenSE")
	ctxSrc := string(ctxP)
	a := ctxSrc
	m := "c20"
	c := 30
	u := "c40"
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

func flow_label_break_taken_string__file() {rt.P("fixture.go:618:6 flow_label_break_taken_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_label_break_taken_string__pkg() {rt.P("fixture.go:623:6 flow_label_break_taken_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_label_break_taken_string__closure() {rt.P("fixture.go:628:6 flow_label_break_taken_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:630:11 func-lit")
		a := ctxSrc
		m := "c20"
		c := 30
		u := "c40"
		_ = u
		r := ""
		outer:
		for i := 0; i < 2; i++ {
			r = a
			switch {
			case c >= 0 && rt.D():
				break outer
			}
			r = m
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:655:18 ctxImplSE.Run")
	a := ctxSrc
	m := "c20"
	c := 30
	u := "c40"
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

func flow_label_break_taken_string__iface() {rt.P("fixture.go:674:6 flow_label_break_taken_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_label_break_taken_string__field() {rt.P("fixture.go:682:6 flow_label_break_taken_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	m := "c20"
	c := 30
	u := "c40"
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

func flow_label_break_taken_string__elem() {rt.P("fixture.go:705:6 flow_label_break_taken_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	m := "c20"
	c := 30
	u := "c40"
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:727:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_label_break_taken_string__ref() {rt.P("fixture.go:731:6 flow_label_break_taken_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	m := "c20"
	c := 30
	u := "c40"
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:754:6 ctxCallSC")
	a := "c10"
	m := "c20"
	c := 30
	u := ctxSrc
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:773:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:778:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:783:6 ctxGenSC")
	ctxSrc := string(ctxP)
	a := "c10"
	m := "c20"
	c := 30
	u := ctxSrc
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:803:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:808:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:813:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:815:11 func-lit")
		a := "c10"
		m := "c20"
		c := 30
		u := ctxSrc
		_ = u
		r := ""
		outer:
		for i := 0; i < 2; i++ {
			r = a
			switch {
			case c >= 0 && rt.D():
				break outer
			}
			r = m
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:840:18 ctxImplSC.Run")
	a := "c10"
	m := "c20"
	c := 30
	u := ctxSrc
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:859:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:867:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := "c10"
	m := "c20"
	c := 30
	u := ctxSrc
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:890:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	a := "c10"
	m := "c20"
	c := 30
	u := ctxSrc
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:912:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:916:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := "c10"
	m := "c20"
	c := 30
	u := ctxSrc
	_ = u
	r := ""
	outer:
	for i := 0; i < 2; i++ {
		r = a
		switch {
		case c >= 0 && rt.D():
			break outer
		}
		r = m
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_label_break_taken__call": flow_label_break_taken__call,
	"flow_label_break_taken__generic": flow_label_break_taken__generic,
	"flow_label_break_taken__file": flow_label_break_taken__file,
	"flow_label_break_taken__pkg": flow_label_break_taken__pkg,
	"flow_label_break_taken__closure": flow_label_break_taken__closure,
	"flow_label_break_taken__iface": flow_label_break_taken__iface,
	"flow_label_break_taken__field": flow_label_break_taken__field,
	"flow_label_break_taken__elem": flow_label_break_taken__elem,
	"flow_label_break_taken__ref": flow_label_break_taken__ref,
	"flow_label_break_cond__call": flow_label_break_cond__call,
	"flow_label_break_cond__generic": flow_label_break_cond__generic,
	"flow_label_break_cond__file": flow_label_break_cond__file,
	"flow_label_break_cond__pkg": flow_label_break_cond__pkg,
	"flow_label_break_cond__closure": flow_label_break_cond__closure,
	"flow_label_break_cond__iface": flow_label_break_cond__iface,
	"flow_label_break_cond__field": flow_label_break_cond__field,
	"flow_label_break_cond__elem": flow_label_break_cond__elem,
	"flow_label_break_cond__ref": flow_label_break_cond__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_label_break_taken_string__call": flow_label_break_taken_string__call,
	"flow_label_break_taken_string__generic": flow_label_break_taken_string__generic,
	"flow_label_break_taken_string__file": flow_label_break_taken_string__file,
	"flow_label_break_taken_string__pkg": flow_label_break_taken_string__pkg,
	"flow_label_break_taken_string__closure": flow_label_break_taken_string__closure,
	"flow_label_break_taken_string__iface": flow_label_break_taken_string__iface,
	"flow_label_break_taken_string__field": flow_label_break_taken_string__field,
	"flow_label_break_taken_string__elem": flow_label_break_taken_string__elem,
	"flow_label_break_taken_string__ref": flow_label_break_taken_string__ref,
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
