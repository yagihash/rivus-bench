package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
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

func flow_label_continue_not_taken__call() {rt.P("fixture.go:30:6 flow_label_continue_not_taken__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_label_continue_not_taken__generic() {rt.P("fixture.go:36:6 flow_label_continue_not_taken__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:42:6 ctxGenE")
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

func flow_label_continue_not_taken__closure() {rt.P("fixture.go:60:6 flow_label_continue_not_taken__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:62:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:86:17 ctxImplE.Run")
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

func flow_label_continue_not_taken__iface() {rt.P("fixture.go:103:6 flow_label_continue_not_taken__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:112:22 ctxBoxE.Run")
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

func flow_label_continue_not_taken__field() {rt.P("fixture.go:129:6 flow_label_continue_not_taken__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:137:6 ctxElemE")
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

func flow_label_continue_not_taken__elem() {rt.P("fixture.go:154:6 flow_label_continue_not_taken__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:161:6 ctxOutE")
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

func flow_label_continue_not_taken__ref() {rt.P("fixture.go:178:6 flow_label_continue_not_taken__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:186:6 ctxCallI")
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

func flow_label_continue_cond__call() {rt.P("fixture.go:203:6 flow_label_continue_cond__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_label_continue_cond__generic() {rt.P("fixture.go:209:6 flow_label_continue_cond__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:215:6 ctxGenI")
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

func flow_label_continue_cond__closure() {rt.P("fixture.go:233:6 flow_label_continue_cond__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:235:11 func-lit")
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

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:259:17 ctxImplI.Run")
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

func flow_label_continue_cond__iface() {rt.P("fixture.go:276:6 flow_label_continue_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:285:22 ctxBoxI.Run")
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

func flow_label_continue_cond__field() {rt.P("fixture.go:302:6 flow_label_continue_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:310:6 ctxElemI")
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

func flow_label_continue_cond__elem() {rt.P("fixture.go:327:6 flow_label_continue_cond__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:334:6 ctxOutI")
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

func flow_label_continue_cond__ref() {rt.P("fixture.go:351:6 flow_label_continue_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:359:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:376:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:382:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:388:6 ctxGenC")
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

func ctrl_1__closure() {rt.P("fixture.go:406:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:408:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:432:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:449:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:458:22 ctxBoxC.Run")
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

func ctrl_1__field() {rt.P("fixture.go:475:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:483:6 ctxElemC")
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

func ctrl_1__elem() {rt.P("fixture.go:500:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:507:6 ctxOutC")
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

func ctrl_1__ref() {rt.P("fixture.go:524:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_label_continue_not_taken__call": flow_label_continue_not_taken__call,
	"flow_label_continue_not_taken__generic": flow_label_continue_not_taken__generic,
	"flow_label_continue_not_taken__closure": flow_label_continue_not_taken__closure,
	"flow_label_continue_not_taken__iface": flow_label_continue_not_taken__iface,
	"flow_label_continue_not_taken__field": flow_label_continue_not_taken__field,
	"flow_label_continue_not_taken__elem": flow_label_continue_not_taken__elem,
	"flow_label_continue_not_taken__ref": flow_label_continue_not_taken__ref,
	"flow_label_continue_cond__call": flow_label_continue_cond__call,
	"flow_label_continue_cond__generic": flow_label_continue_cond__generic,
	"flow_label_continue_cond__closure": flow_label_continue_cond__closure,
	"flow_label_continue_cond__iface": flow_label_continue_cond__iface,
	"flow_label_continue_cond__field": flow_label_continue_cond__field,
	"flow_label_continue_cond__elem": flow_label_continue_cond__elem,
	"flow_label_continue_cond__ref": flow_label_continue_cond__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
