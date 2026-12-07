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
	b := 20
	c := 30
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func flow_switch_break_taken__call() {rt.P("fixture.go:35:6 flow_switch_break_taken__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_switch_break_taken__generic() {rt.P("fixture.go:40:6 flow_switch_break_taken__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:45:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	b := 20
	c := 30
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func flow_switch_break_taken__closure() {rt.P("fixture.go:68:6 flow_switch_break_taken__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:70:11 func-lit")
		a := ctxSrc
		b := 20
		c := 30
		u := 40
		_ = u
		r := 0
		out := 0
		for i := 0; i < 2; i++ {
			switch {
			case c >= 0:
				r = a
				if rt.D() {
					break
				}
				r = b
			}
			out = r
		}
		sink(out)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:98:17 ctxImplE.Run")
	a := ctxSrc
	b := 20
	c := 30
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func flow_switch_break_taken__iface() {rt.P("fixture.go:120:6 flow_switch_break_taken__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_switch_break_taken__field() {rt.P("fixture.go:128:6 flow_switch_break_taken__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	b := 20
	c := 30
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func flow_switch_break_taken__elem() {rt.P("fixture.go:154:6 flow_switch_break_taken__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	b := 20
	c := 30
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:179:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_switch_break_taken__ref() {rt.P("fixture.go:183:6 flow_switch_break_taken__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	b := 20
	c := 30
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:209:6 ctxCallI")
	a := 10
	b := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func flow_switch_break_cond__call() {rt.P("fixture.go:231:6 flow_switch_break_cond__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_switch_break_cond__generic() {rt.P("fixture.go:236:6 flow_switch_break_cond__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:241:6 ctxGenI")
	ctxSrc := int(ctxP)
	a := 10
	b := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func flow_switch_break_cond__closure() {rt.P("fixture.go:264:6 flow_switch_break_cond__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:266:11 func-lit")
		a := 10
		b := 20
		c := ctxSrc
		u := 40
		_ = u
		r := 0
		out := 0
		for i := 0; i < 2; i++ {
			switch {
			case c >= 0:
				r = a
				if rt.D() {
					break
				}
				r = b
			}
			out = r
		}
		sink(out)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:294:17 ctxImplI.Run")
	a := 10
	b := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func flow_switch_break_cond__iface() {rt.P("fixture.go:316:6 flow_switch_break_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_switch_break_cond__field() {rt.P("fixture.go:324:6 flow_switch_break_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := 10
	b := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func flow_switch_break_cond__elem() {rt.P("fixture.go:350:6 flow_switch_break_cond__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := 10
	b := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:375:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_switch_break_cond__ref() {rt.P("fixture.go:379:6 flow_switch_break_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := 10
	b := 20
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:405:6 ctxCallC")
	a := 10
	b := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func ctrl_1__call() {rt.P("fixture.go:427:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:432:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:437:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	b := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func ctrl_1__closure() {rt.P("fixture.go:460:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:462:11 func-lit")
		a := 10
		b := 20
		c := 30
		u := ctxSrc
		_ = u
		r := 0
		out := 0
		for i := 0; i < 2; i++ {
			switch {
			case c >= 0:
				r = a
				if rt.D() {
					break
				}
				r = b
			}
			out = r
		}
		sink(out)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:490:17 ctxImplC.Run")
	a := 10
	b := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func ctrl_1__iface() {rt.P("fixture.go:512:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:520:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := 10
	b := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func ctrl_1__elem() {rt.P("fixture.go:546:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := 10
	b := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:571:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:575:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := 10
	b := 20
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	out := 0
	for i := 0; i < 2; i++ {
		switch {
		case c >= 0:
			r = a
			if rt.D() {
				break
			}
			r = b
		}
		out = r
	}
	sink(out)
}

var flowVariants = map[string]func(){
	"flow_switch_break_taken__call": flow_switch_break_taken__call,
	"flow_switch_break_taken__generic": flow_switch_break_taken__generic,
	"flow_switch_break_taken__closure": flow_switch_break_taken__closure,
	"flow_switch_break_taken__iface": flow_switch_break_taken__iface,
	"flow_switch_break_taken__field": flow_switch_break_taken__field,
	"flow_switch_break_taken__elem": flow_switch_break_taken__elem,
	"flow_switch_break_taken__ref": flow_switch_break_taken__ref,
	"flow_switch_break_cond__call": flow_switch_break_cond__call,
	"flow_switch_break_cond__generic": flow_switch_break_cond__generic,
	"flow_switch_break_cond__closure": flow_switch_break_cond__closure,
	"flow_switch_break_cond__iface": flow_switch_break_cond__iface,
	"flow_switch_break_cond__field": flow_switch_break_cond__field,
	"flow_switch_break_cond__elem": flow_switch_break_cond__elem,
	"flow_switch_break_cond__ref": flow_switch_break_cond__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
