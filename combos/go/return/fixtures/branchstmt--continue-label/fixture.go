package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/branchstmt--continue-label/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	return out
}

func flow_label_continue_not_taken__call() {rt.P("fixture.go:31:6 flow_label_continue_not_taken__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_label_continue_not_taken__generic() {rt.P("fixture.go:37:6 flow_label_continue_not_taken__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:43:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	return out
}

func flow_label_continue_not_taken__file() {rt.P("fixture.go:61:6 flow_label_continue_not_taken__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_label_continue_not_taken__pkg() {rt.P("fixture.go:67:6 flow_label_continue_not_taken__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_label_continue_not_taken__closure() {rt.P("fixture.go:73:6 flow_label_continue_not_taken__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:75:11 func-lit")
		a := ctxSrc
		c := 30
		u := 40
		_ = u
		out := 20
		outer:
		for i := 0; i < 2; i++ {
			switch {
			case c >= 0 && rt.D():
				continue outer
			}
			out = a
		}
		return out
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:99:17 ctxImplE.Run")
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	return out
}

func flow_label_continue_not_taken__iface() {rt.P("fixture.go:116:6 flow_label_continue_not_taken__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:125:22 ctxBoxE.Run")
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	ctxB.f = out
}

func flow_label_continue_not_taken__field() {rt.P("fixture.go:142:6 flow_label_continue_not_taken__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:150:6 ctxElemE")
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	return []int{out}
}

func flow_label_continue_not_taken__elem() {rt.P("fixture.go:167:6 flow_label_continue_not_taken__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:174:6 ctxOutE")
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	*ctxO = out
}

func flow_label_continue_not_taken__ref() {rt.P("fixture.go:191:6 flow_label_continue_not_taken__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:199:6 ctxCallI")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	return out
}

func flow_label_continue_cond__call() {rt.P("fixture.go:216:6 flow_label_continue_cond__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_label_continue_cond__generic() {rt.P("fixture.go:222:6 flow_label_continue_cond__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:228:6 ctxGenI")
	ctxSrc := int(ctxP)
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	return out
}

func flow_label_continue_cond__file() {rt.P("fixture.go:246:6 flow_label_continue_cond__file")
	ctxS := source()
	ctxR := ctxFileI(ctxS)
	sink(ctxR)
}

func flow_label_continue_cond__pkg() {rt.P("fixture.go:252:6 flow_label_continue_cond__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgI(ctxS)
	sink(ctxR)
}

func flow_label_continue_cond__closure() {rt.P("fixture.go:258:6 flow_label_continue_cond__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:260:11 func-lit")
		a := 10
		c := ctxSrc
		u := 40
		_ = u
		out := 20
		outer:
		for i := 0; i < 2; i++ {
			switch {
			case c >= 0 && rt.D():
				continue outer
			}
			out = a
		}
		return out
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:284:17 ctxImplI.Run")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	return out
}

func flow_label_continue_cond__iface() {rt.P("fixture.go:301:6 flow_label_continue_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:310:22 ctxBoxI.Run")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	ctxB.f = out
}

func flow_label_continue_cond__field() {rt.P("fixture.go:327:6 flow_label_continue_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:335:6 ctxElemI")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	return []int{out}
}

func flow_label_continue_cond__elem() {rt.P("fixture.go:352:6 flow_label_continue_cond__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:359:6 ctxOutI")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	*ctxO = out
}

func flow_label_continue_cond__ref() {rt.P("fixture.go:376:6 flow_label_continue_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:384:6 ctxCallC")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	return out
}

func ctrl_1__call() {rt.P("fixture.go:401:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:407:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:413:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	return out
}

func ctrl_1__file() {rt.P("fixture.go:431:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:437:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:443:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:445:11 func-lit")
		a := 10
		c := 30
		u := ctxSrc
		_ = u
		out := 20
		outer:
		for i := 0; i < 2; i++ {
			switch {
			case c >= 0 && rt.D():
				continue outer
			}
			out = a
		}
		return out
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:469:17 ctxImplC.Run")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	return out
}

func ctrl_1__iface() {rt.P("fixture.go:486:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:495:22 ctxBoxC.Run")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	ctxB.f = out
}

func ctrl_1__field() {rt.P("fixture.go:512:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:520:6 ctxElemC")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	return []int{out}
}

func ctrl_1__elem() {rt.P("fixture.go:537:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:544:6 ctxOutC")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	out := 20
	outer:
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0 && rt.D():
			continue outer
		}
		out = a
	}
	*ctxO = out
}

func ctrl_1__ref() {rt.P("fixture.go:561:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_label_continue_not_taken__call": flow_label_continue_not_taken__call,
	"flow_label_continue_not_taken__generic": flow_label_continue_not_taken__generic,
	"flow_label_continue_not_taken__file": flow_label_continue_not_taken__file,
	"flow_label_continue_not_taken__pkg": flow_label_continue_not_taken__pkg,
	"flow_label_continue_not_taken__closure": flow_label_continue_not_taken__closure,
	"flow_label_continue_not_taken__iface": flow_label_continue_not_taken__iface,
	"flow_label_continue_not_taken__field": flow_label_continue_not_taken__field,
	"flow_label_continue_not_taken__elem": flow_label_continue_not_taken__elem,
	"flow_label_continue_not_taken__ref": flow_label_continue_not_taken__ref,
	"flow_label_continue_cond__call": flow_label_continue_cond__call,
	"flow_label_continue_cond__generic": flow_label_continue_cond__generic,
	"flow_label_continue_cond__file": flow_label_continue_cond__file,
	"flow_label_continue_cond__pkg": flow_label_continue_cond__pkg,
	"flow_label_continue_cond__closure": flow_label_continue_cond__closure,
	"flow_label_continue_cond__iface": flow_label_continue_cond__iface,
	"flow_label_continue_cond__field": flow_label_continue_cond__field,
	"flow_label_continue_cond__elem": flow_label_continue_cond__elem,
	"flow_label_continue_cond__ref": flow_label_continue_cond__ref,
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
