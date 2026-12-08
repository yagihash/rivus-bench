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

func flow_switch_break_taken__call() {rt.P("fixture.go:35:6 flow_switch_break_taken__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_switch_break_taken__generic() {rt.P("fixture.go:41:6 flow_switch_break_taken__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:47:6 ctxGenE")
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

func flow_switch_break_taken__closure() {rt.P("fixture.go:70:6 flow_switch_break_taken__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:72:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:101:17 ctxImplE.Run")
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

func flow_switch_break_taken__iface() {rt.P("fixture.go:123:6 flow_switch_break_taken__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:132:22 ctxBoxE.Run")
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

func flow_switch_break_taken__field() {rt.P("fixture.go:154:6 flow_switch_break_taken__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:162:6 ctxElemE")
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

func flow_switch_break_taken__elem() {rt.P("fixture.go:184:6 flow_switch_break_taken__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:191:6 ctxOutE")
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

func flow_switch_break_taken__ref() {rt.P("fixture.go:213:6 flow_switch_break_taken__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:221:6 ctxCallI")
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

func flow_switch_break_cond__call() {rt.P("fixture.go:243:6 flow_switch_break_cond__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_switch_break_cond__generic() {rt.P("fixture.go:249:6 flow_switch_break_cond__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:255:6 ctxGenI")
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

func flow_switch_break_cond__closure() {rt.P("fixture.go:278:6 flow_switch_break_cond__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:280:11 func-lit")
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

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:309:17 ctxImplI.Run")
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

func flow_switch_break_cond__iface() {rt.P("fixture.go:331:6 flow_switch_break_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:340:22 ctxBoxI.Run")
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

func flow_switch_break_cond__field() {rt.P("fixture.go:362:6 flow_switch_break_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:370:6 ctxElemI")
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

func flow_switch_break_cond__elem() {rt.P("fixture.go:392:6 flow_switch_break_cond__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:399:6 ctxOutI")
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

func flow_switch_break_cond__ref() {rt.P("fixture.go:421:6 flow_switch_break_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:429:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:451:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:457:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:463:6 ctxGenC")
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

func ctrl_1__closure() {rt.P("fixture.go:486:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:488:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:517:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:539:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:548:22 ctxBoxC.Run")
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

func ctrl_1__field() {rt.P("fixture.go:570:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:578:6 ctxElemC")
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

func ctrl_1__elem() {rt.P("fixture.go:600:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:607:6 ctxOutC")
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

func ctrl_1__ref() {rt.P("fixture.go:629:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
