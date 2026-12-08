package main

import (
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_sortfunc_moved__call_big() int {rt.P("fixture.go:15:6 flow_sortfunc_moved__call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:23:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__call_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:28:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	return r
}

func flow_sortfunc_moved__call() {rt.P("fixture.go:41:6 flow_sortfunc_moved__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_sortfunc_moved__generic_big() int {rt.P("fixture.go:47:6 flow_sortfunc_moved__generic_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sortfunc_moved__generic() {rt.P("fixture.go:55:6 flow_sortfunc_moved__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:61:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__generic_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:67:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	return r
}

func flow_sortfunc_moved__closure_big() int {rt.P("fixture.go:80:6 flow_sortfunc_moved__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sortfunc_moved__closure() {rt.P("fixture.go:88:6 flow_sortfunc_moved__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:90:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := []int{flow_sortfunc_moved__closure_big(), x}
		slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:95:22 func-lit")
			if a < b {
				return -1
			}
			if a > b {
				return 1
			}
			return 0
		})
		r := s[0]
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_sortfunc_moved__iface_big() int {rt.P("fixture.go:111:6 flow_sortfunc_moved__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:123:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__iface_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:128:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	return r
}

func flow_sortfunc_moved__iface() {rt.P("fixture.go:141:6 flow_sortfunc_moved__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_sortfunc_moved__field_big() int {rt.P("fixture.go:148:6 flow_sortfunc_moved__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:158:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__field_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:163:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	ctxB.f = r
}

func flow_sortfunc_moved__field() {rt.P("fixture.go:176:6 flow_sortfunc_moved__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_sortfunc_moved__elem_big() int {rt.P("fixture.go:184:6 flow_sortfunc_moved__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:192:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__elem_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:197:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	return []int{r}
}

func flow_sortfunc_moved__elem() {rt.P("fixture.go:210:6 flow_sortfunc_moved__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_sortfunc_moved__ref_big() int {rt.P("fixture.go:217:6 flow_sortfunc_moved__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:225:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__ref_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:230:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	*ctxO = r
}

func flow_sortfunc_moved__ref() {rt.P("fixture.go:243:6 flow_sortfunc_moved__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_big() int {rt.P("fixture.go:251:6 ctrl_1__call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:259:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__call_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:264:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	return r
}

func ctrl_1__call() {rt.P("fixture.go:277:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_big() int {rt.P("fixture.go:283:6 ctrl_1__generic_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:291:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:297:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__generic_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:303:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	return r
}

func ctrl_1__closure_big() int {rt.P("fixture.go:316:6 ctrl_1__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:324:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:326:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := []int{ctrl_1__closure_big(), x}
		slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:331:22 func-lit")
			if a < b {
				return -1
			}
			if a > b {
				return 1
			}
			return 0
		})
		r := s[0]
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_big() int {rt.P("fixture.go:347:6 ctrl_1__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:359:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__iface_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:364:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:377:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_big() int {rt.P("fixture.go:384:6 ctrl_1__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:394:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__field_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:399:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:412:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_big() int {rt.P("fixture.go:420:6 ctrl_1__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:428:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__elem_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:433:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:446:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_big() int {rt.P("fixture.go:453:6 ctrl_1__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:461:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__ref_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:466:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:479:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_sortfunc_moved__call": flow_sortfunc_moved__call,
	"flow_sortfunc_moved__generic": flow_sortfunc_moved__generic,
	"flow_sortfunc_moved__closure": flow_sortfunc_moved__closure,
	"flow_sortfunc_moved__iface": flow_sortfunc_moved__iface,
	"flow_sortfunc_moved__field": flow_sortfunc_moved__field,
	"flow_sortfunc_moved__elem": flow_sortfunc_moved__elem,
	"flow_sortfunc_moved__ref": flow_sortfunc_moved__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
