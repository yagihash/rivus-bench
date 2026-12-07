package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/branchstmt--break-in-switch/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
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

func flow_switch_break_taken__call() {rt.P("fixture.go:36:6 flow_switch_break_taken__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_switch_break_taken__generic() {rt.P("fixture.go:41:6 flow_switch_break_taken__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:46:6 ctxGenE")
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

func flow_switch_break_taken__file() {rt.P("fixture.go:69:6 flow_switch_break_taken__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_switch_break_taken__pkg() {rt.P("fixture.go:74:6 flow_switch_break_taken__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_switch_break_taken__closure() {rt.P("fixture.go:79:6 flow_switch_break_taken__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:81:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:109:17 ctxImplE.Run")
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

func flow_switch_break_taken__iface() {rt.P("fixture.go:131:6 flow_switch_break_taken__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_switch_break_taken__field() {rt.P("fixture.go:139:6 flow_switch_break_taken__field")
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

func flow_switch_break_taken__elem() {rt.P("fixture.go:165:6 flow_switch_break_taken__elem")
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

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:190:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_switch_break_taken__ref() {rt.P("fixture.go:194:6 flow_switch_break_taken__ref")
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

func ctxCallI(ctxSrc int) {rt.P("fixture.go:220:6 ctxCallI")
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

func flow_switch_break_cond__call() {rt.P("fixture.go:242:6 flow_switch_break_cond__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_switch_break_cond__generic() {rt.P("fixture.go:247:6 flow_switch_break_cond__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:252:6 ctxGenI")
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

func flow_switch_break_cond__file() {rt.P("fixture.go:275:6 flow_switch_break_cond__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_switch_break_cond__pkg() {rt.P("fixture.go:280:6 flow_switch_break_cond__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_switch_break_cond__closure() {rt.P("fixture.go:285:6 flow_switch_break_cond__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:287:11 func-lit")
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

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:315:17 ctxImplI.Run")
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

func flow_switch_break_cond__iface() {rt.P("fixture.go:337:6 flow_switch_break_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_switch_break_cond__field() {rt.P("fixture.go:345:6 flow_switch_break_cond__field")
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

func flow_switch_break_cond__elem() {rt.P("fixture.go:371:6 flow_switch_break_cond__elem")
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

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:396:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_switch_break_cond__ref() {rt.P("fixture.go:400:6 flow_switch_break_cond__ref")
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:426:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:448:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:453:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:458:6 ctxGenC")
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

func ctrl_1__file() {rt.P("fixture.go:481:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:486:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:491:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:493:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:521:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:543:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:551:6 ctrl_1__field")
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

func ctrl_1__elem() {rt.P("fixture.go:577:6 ctrl_1__elem")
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

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:602:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:606:6 ctrl_1__ref")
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
