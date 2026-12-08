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
	return r
}

func flow_label_break_taken__call() {rt.P("fixture.go:32:6 flow_label_break_taken__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_label_break_taken__generic() {rt.P("fixture.go:38:6 flow_label_break_taken__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:44:6 ctxGenE")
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
	return r
}

func flow_label_break_taken__closure() {rt.P("fixture.go:64:6 flow_label_break_taken__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:66:11 func-lit")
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
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:92:17 ctxImplE.Run")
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
	return r
}

func flow_label_break_taken__iface() {rt.P("fixture.go:111:6 flow_label_break_taken__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:120:22 ctxBoxE.Run")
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
	ctxB.f = r
}

func flow_label_break_taken__field() {rt.P("fixture.go:139:6 flow_label_break_taken__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:147:6 ctxElemE")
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
	return []int{r}
}

func flow_label_break_taken__elem() {rt.P("fixture.go:166:6 flow_label_break_taken__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:173:6 ctxOutE")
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
	*ctxO = r
}

func flow_label_break_taken__ref() {rt.P("fixture.go:192:6 flow_label_break_taken__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:200:6 ctxCallI")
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
	return r
}

func flow_label_break_cond__call() {rt.P("fixture.go:219:6 flow_label_break_cond__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_label_break_cond__generic() {rt.P("fixture.go:225:6 flow_label_break_cond__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:231:6 ctxGenI")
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
	return r
}

func flow_label_break_cond__closure() {rt.P("fixture.go:251:6 flow_label_break_cond__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:253:11 func-lit")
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
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:279:17 ctxImplI.Run")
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
	return r
}

func flow_label_break_cond__iface() {rt.P("fixture.go:298:6 flow_label_break_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:307:22 ctxBoxI.Run")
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
	ctxB.f = r
}

func flow_label_break_cond__field() {rt.P("fixture.go:326:6 flow_label_break_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:334:6 ctxElemI")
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
	return []int{r}
}

func flow_label_break_cond__elem() {rt.P("fixture.go:353:6 flow_label_break_cond__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:360:6 ctxOutI")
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
	*ctxO = r
}

func flow_label_break_cond__ref() {rt.P("fixture.go:379:6 flow_label_break_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:387:6 ctxCallC")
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
	return r
}

func ctrl_1__call() {rt.P("fixture.go:406:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:412:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:418:6 ctxGenC")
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
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:438:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:440:11 func-lit")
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
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:466:17 ctxImplC.Run")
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
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:485:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:494:22 ctxBoxC.Run")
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
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:513:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:521:6 ctxElemC")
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
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:540:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:547:6 ctxOutC")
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
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:566:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_label_break_taken__call": flow_label_break_taken__call,
	"flow_label_break_taken__generic": flow_label_break_taken__generic,
	"flow_label_break_taken__closure": flow_label_break_taken__closure,
	"flow_label_break_taken__iface": flow_label_break_taken__iface,
	"flow_label_break_taken__field": flow_label_break_taken__field,
	"flow_label_break_taken__elem": flow_label_break_taken__elem,
	"flow_label_break_taken__ref": flow_label_break_taken__ref,
	"flow_label_break_cond__call": flow_label_break_cond__call,
	"flow_label_break_cond__generic": flow_label_break_cond__generic,
	"flow_label_break_cond__closure": flow_label_break_cond__closure,
	"flow_label_break_cond__iface": flow_label_break_cond__iface,
	"flow_label_break_cond__field": flow_label_break_cond__field,
	"flow_label_break_cond__elem": flow_label_break_cond__elem,
	"flow_label_break_cond__ref": flow_label_break_cond__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
