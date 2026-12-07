package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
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

func flow_label_break_taken__call() {rt.P("fixture.go:32:6 flow_label_break_taken__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_label_break_taken__generic() {rt.P("fixture.go:37:6 flow_label_break_taken__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:42:6 ctxGenE")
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

func flow_label_break_taken__closure() {rt.P("fixture.go:62:6 flow_label_break_taken__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:64:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:89:17 ctxImplE.Run")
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

func flow_label_break_taken__iface() {rt.P("fixture.go:108:6 flow_label_break_taken__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_label_break_taken__field() {rt.P("fixture.go:116:6 flow_label_break_taken__field")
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

func flow_label_break_taken__elem() {rt.P("fixture.go:139:6 flow_label_break_taken__elem")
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

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:161:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_label_break_taken__ref() {rt.P("fixture.go:165:6 flow_label_break_taken__ref")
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

func ctxCallI(ctxSrc int) {rt.P("fixture.go:188:6 ctxCallI")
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

func flow_label_break_cond__call() {rt.P("fixture.go:207:6 flow_label_break_cond__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_label_break_cond__generic() {rt.P("fixture.go:212:6 flow_label_break_cond__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:217:6 ctxGenI")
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

func flow_label_break_cond__closure() {rt.P("fixture.go:237:6 flow_label_break_cond__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:239:11 func-lit")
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

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:264:17 ctxImplI.Run")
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

func flow_label_break_cond__iface() {rt.P("fixture.go:283:6 flow_label_break_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_label_break_cond__field() {rt.P("fixture.go:291:6 flow_label_break_cond__field")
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

func flow_label_break_cond__elem() {rt.P("fixture.go:314:6 flow_label_break_cond__elem")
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

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:336:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_label_break_cond__ref() {rt.P("fixture.go:340:6 flow_label_break_cond__ref")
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:363:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:382:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:387:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:392:6 ctxGenC")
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

func ctrl_1__closure() {rt.P("fixture.go:412:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:414:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:439:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:458:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:466:6 ctrl_1__field")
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

func ctrl_1__elem() {rt.P("fixture.go:489:6 ctrl_1__elem")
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

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:511:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:515:6 ctrl_1__ref")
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
