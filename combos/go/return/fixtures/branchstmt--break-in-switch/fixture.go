package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/branchstmt--break-in-switch/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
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
	return out
}

func flow_switch_break_taken__call() {rt.P("fixture.go:36:6 flow_switch_break_taken__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_switch_break_taken__generic() {rt.P("fixture.go:42:6 flow_switch_break_taken__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:48:6 ctxGenE")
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
	return out
}

func flow_switch_break_taken__file() {rt.P("fixture.go:71:6 flow_switch_break_taken__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_switch_break_taken__pkg() {rt.P("fixture.go:77:6 flow_switch_break_taken__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_switch_break_taken__closure() {rt.P("fixture.go:83:6 flow_switch_break_taken__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:85:11 func-lit")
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
		return out
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:114:17 ctxImplE.Run")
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
	return out
}

func flow_switch_break_taken__iface() {rt.P("fixture.go:136:6 flow_switch_break_taken__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:145:22 ctxBoxE.Run")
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
	ctxB.f = out
}

func flow_switch_break_taken__field() {rt.P("fixture.go:167:6 flow_switch_break_taken__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:175:6 ctxElemE")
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
	return []int{out}
}

func flow_switch_break_taken__elem() {rt.P("fixture.go:197:6 flow_switch_break_taken__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:204:6 ctxOutE")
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
	*ctxO = out
}

func flow_switch_break_taken__ref() {rt.P("fixture.go:226:6 flow_switch_break_taken__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:234:6 ctxCallI")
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
	return out
}

func flow_switch_break_cond__call() {rt.P("fixture.go:256:6 flow_switch_break_cond__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_switch_break_cond__generic() {rt.P("fixture.go:262:6 flow_switch_break_cond__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:268:6 ctxGenI")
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
	return out
}

func flow_switch_break_cond__file() {rt.P("fixture.go:291:6 flow_switch_break_cond__file")
	ctxS := source()
	ctxR := ctxFileI(ctxS)
	sink(ctxR)
}

func flow_switch_break_cond__pkg() {rt.P("fixture.go:297:6 flow_switch_break_cond__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgI(ctxS)
	sink(ctxR)
}

func flow_switch_break_cond__closure() {rt.P("fixture.go:303:6 flow_switch_break_cond__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:305:11 func-lit")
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
		return out
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:334:17 ctxImplI.Run")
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
	return out
}

func flow_switch_break_cond__iface() {rt.P("fixture.go:356:6 flow_switch_break_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:365:22 ctxBoxI.Run")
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
	ctxB.f = out
}

func flow_switch_break_cond__field() {rt.P("fixture.go:387:6 flow_switch_break_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:395:6 ctxElemI")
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
	return []int{out}
}

func flow_switch_break_cond__elem() {rt.P("fixture.go:417:6 flow_switch_break_cond__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:424:6 ctxOutI")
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
	*ctxO = out
}

func flow_switch_break_cond__ref() {rt.P("fixture.go:446:6 flow_switch_break_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:454:6 ctxCallC")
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
	return out
}

func ctrl_1__call() {rt.P("fixture.go:476:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:482:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:488:6 ctxGenC")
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
	return out
}

func ctrl_1__file() {rt.P("fixture.go:511:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:517:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:523:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:525:11 func-lit")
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
		return out
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:554:17 ctxImplC.Run")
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
	return out
}

func ctrl_1__iface() {rt.P("fixture.go:576:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:585:22 ctxBoxC.Run")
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
	ctxB.f = out
}

func ctrl_1__field() {rt.P("fixture.go:607:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:615:6 ctxElemC")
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
	return []int{out}
}

func ctrl_1__elem() {rt.P("fixture.go:637:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:644:6 ctxOutC")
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
	*ctxO = out
}

func ctrl_1__ref() {rt.P("fixture.go:666:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_switch_break_taken__call": flow_switch_break_taken__call,
	"flow_switch_break_taken__generic": flow_switch_break_taken__generic,
	"flow_switch_break_taken__file": flow_switch_break_taken__file,
	"flow_switch_break_taken__pkg": flow_switch_break_taken__pkg,
	"flow_switch_break_taken__closure": flow_switch_break_taken__closure,
	"flow_switch_break_taken__iface": flow_switch_break_taken__iface,
	"flow_switch_break_taken__field": flow_switch_break_taken__field,
	"flow_switch_break_taken__elem": flow_switch_break_taken__elem,
	"flow_switch_break_taken__ref": flow_switch_break_taken__ref,
	"flow_switch_break_cond__call": flow_switch_break_cond__call,
	"flow_switch_break_cond__generic": flow_switch_break_cond__generic,
	"flow_switch_break_cond__file": flow_switch_break_cond__file,
	"flow_switch_break_cond__pkg": flow_switch_break_cond__pkg,
	"flow_switch_break_cond__closure": flow_switch_break_cond__closure,
	"flow_switch_break_cond__iface": flow_switch_break_cond__iface,
	"flow_switch_break_cond__field": flow_switch_break_cond__field,
	"flow_switch_break_cond__elem": flow_switch_break_cond__elem,
	"flow_switch_break_cond__ref": flow_switch_break_cond__ref,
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
