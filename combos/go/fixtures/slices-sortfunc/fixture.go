package main

import (
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/slices-sortfunc/carrier"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_sortfunc_moved__call_big() int {rt.P("fixture.go:16:6 flow_sortfunc_moved__call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:24:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__call_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:29:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func flow_sortfunc_moved__call() {rt.P("fixture.go:42:6 flow_sortfunc_moved__call")
	ctxS := source()
	ctxCallE(ctxS)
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
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:60:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__generic_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:66:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func flow_sortfunc_moved__file_big() int {rt.P("fixture.go:79:6 flow_sortfunc_moved__file_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sortfunc_moved__file() {rt.P("fixture.go:87:6 flow_sortfunc_moved__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_sortfunc_moved__pkg() {rt.P("fixture.go:92:6 flow_sortfunc_moved__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_sortfunc_moved__closure_big() int {rt.P("fixture.go:97:6 flow_sortfunc_moved__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sortfunc_moved__closure() {rt.P("fixture.go:105:6 flow_sortfunc_moved__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:107:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := []int{flow_sortfunc_moved__closure_big(), x}
		slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:112:22 func-lit")
			if a < b {
				return -1
			}
			if a > b {
				return 1
			}
			return 0
		})
		r := s[0]
		sink(r)
	}
	ctxCl()
}

func flow_sortfunc_moved__iface_big() int {rt.P("fixture.go:127:6 flow_sortfunc_moved__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:139:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__iface_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:144:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func flow_sortfunc_moved__iface() {rt.P("fixture.go:157:6 flow_sortfunc_moved__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_sortfunc_moved__field_big() int {rt.P("fixture.go:163:6 flow_sortfunc_moved__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxE struct{ f int }

func flow_sortfunc_moved__field() {rt.P("fixture.go:173:6 flow_sortfunc_moved__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__field_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:182:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func flow_sortfunc_moved__elem_big() int {rt.P("fixture.go:195:6 flow_sortfunc_moved__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sortfunc_moved__elem() {rt.P("fixture.go:203:6 flow_sortfunc_moved__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__elem_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:211:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func flow_sortfunc_moved__ref_big() int {rt.P("fixture.go:224:6 flow_sortfunc_moved__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:232:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_sortfunc_moved__ref() {rt.P("fixture.go:236:6 flow_sortfunc_moved__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__ref_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:245:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func ctrl_1__call_big() int {rt.P("fixture.go:258:6 ctrl_1__call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:266:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__call_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:271:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:284:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_big() int {rt.P("fixture.go:289:6 ctrl_1__generic_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:297:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:302:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__generic_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:308:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func ctrl_1__file_big() int {rt.P("fixture.go:321:6 ctrl_1__file_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__file() {rt.P("fixture.go:329:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:334:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_big() int {rt.P("fixture.go:339:6 ctrl_1__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:347:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:349:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := []int{ctrl_1__closure_big(), x}
		slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:354:22 func-lit")
			if a < b {
				return -1
			}
			if a > b {
				return 1
			}
			return 0
		})
		r := s[0]
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_big() int {rt.P("fixture.go:369:6 ctrl_1__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:381:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__iface_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:386:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:399:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_big() int {rt.P("fixture.go:405:6 ctrl_1__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:415:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__field_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:424:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func ctrl_1__elem_big() int {rt.P("fixture.go:437:6 ctrl_1__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__elem() {rt.P("fixture.go:445:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__elem_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:453:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func ctrl_1__ref_big() int {rt.P("fixture.go:466:6 ctrl_1__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:474:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:478:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__ref_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:487:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_sortfunc_moved__call": flow_sortfunc_moved__call,
	"flow_sortfunc_moved__generic": flow_sortfunc_moved__generic,
	"flow_sortfunc_moved__file": flow_sortfunc_moved__file,
	"flow_sortfunc_moved__pkg": flow_sortfunc_moved__pkg,
	"flow_sortfunc_moved__closure": flow_sortfunc_moved__closure,
	"flow_sortfunc_moved__iface": flow_sortfunc_moved__iface,
	"flow_sortfunc_moved__field": flow_sortfunc_moved__field,
	"flow_sortfunc_moved__elem": flow_sortfunc_moved__elem,
	"flow_sortfunc_moved__ref": flow_sortfunc_moved__ref,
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
