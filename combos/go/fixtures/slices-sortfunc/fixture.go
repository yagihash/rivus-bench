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

func flow_sortfunc_moved_string__call_big() string {rt.P("fixture.go:500:6 flow_sortfunc_moved_string__call_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:508:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sortfunc_moved_string__call_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:513:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func flow_sortfunc_moved_string__call() {rt.P("fixture.go:526:6 flow_sortfunc_moved_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_sortfunc_moved_string__generic_big() string {rt.P("fixture.go:531:6 flow_sortfunc_moved_string__generic_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func flow_sortfunc_moved_string__generic() {rt.P("fixture.go:539:6 flow_sortfunc_moved_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:544:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sortfunc_moved_string__generic_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:550:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func flow_sortfunc_moved_string__file_big() string {rt.P("fixture.go:563:6 flow_sortfunc_moved_string__file_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func flow_sortfunc_moved_string__file() {rt.P("fixture.go:571:6 flow_sortfunc_moved_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_sortfunc_moved_string__pkg() {rt.P("fixture.go:576:6 flow_sortfunc_moved_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_sortfunc_moved_string__closure_big() string {rt.P("fixture.go:581:6 flow_sortfunc_moved_string__closure_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func flow_sortfunc_moved_string__closure() {rt.P("fixture.go:589:6 flow_sortfunc_moved_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:591:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		s := []string{flow_sortfunc_moved_string__closure_big(), x}
		slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:596:22 func-lit")
			if a < b {
				return -1
			}
			if a > b {
				return 1
			}
			return 0
		})
		r := s[0]
		sinkString(r)
	}
	ctxCl()
}

func flow_sortfunc_moved_string__iface_big() string {rt.P("fixture.go:611:6 flow_sortfunc_moved_string__iface_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:623:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sortfunc_moved_string__iface_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:628:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func flow_sortfunc_moved_string__iface() {rt.P("fixture.go:641:6 flow_sortfunc_moved_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

func flow_sortfunc_moved_string__field_big() string {rt.P("fixture.go:647:6 flow_sortfunc_moved_string__field_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxBoxSE struct{ f string }

func flow_sortfunc_moved_string__field() {rt.P("fixture.go:657:6 flow_sortfunc_moved_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sortfunc_moved_string__field_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:666:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func flow_sortfunc_moved_string__elem_big() string {rt.P("fixture.go:679:6 flow_sortfunc_moved_string__elem_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func flow_sortfunc_moved_string__elem() {rt.P("fixture.go:687:6 flow_sortfunc_moved_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sortfunc_moved_string__elem_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:695:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func flow_sortfunc_moved_string__ref_big() string {rt.P("fixture.go:708:6 flow_sortfunc_moved_string__ref_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:716:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_sortfunc_moved_string__ref() {rt.P("fixture.go:720:6 flow_sortfunc_moved_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sortfunc_moved_string__ref_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:729:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func ctrl_2__call_big() string {rt.P("fixture.go:742:6 ctrl_2__call_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:750:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__call_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:755:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:768:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic_big() string {rt.P("fixture.go:773:6 ctrl_2__generic_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctrl_2__generic() {rt.P("fixture.go:781:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:786:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__generic_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:792:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func ctrl_2__file_big() string {rt.P("fixture.go:805:6 ctrl_2__file_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctrl_2__file() {rt.P("fixture.go:813:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:818:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure_big() string {rt.P("fixture.go:823:6 ctrl_2__closure_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctrl_2__closure() {rt.P("fixture.go:831:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:833:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		s := []string{ctrl_2__closure_big(), x}
		slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:838:22 func-lit")
			if a < b {
				return -1
			}
			if a > b {
				return 1
			}
			return 0
		})
		r := s[0]
		sinkString(r)
	}
	ctxCl()
}

func ctrl_2__iface_big() string {rt.P("fixture.go:853:6 ctrl_2__iface_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:865:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__iface_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:870:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:883:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func ctrl_2__field_big() string {rt.P("fixture.go:889:6 ctrl_2__field_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:899:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__field_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:908:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func ctrl_2__elem_big() string {rt.P("fixture.go:921:6 ctrl_2__elem_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctrl_2__elem() {rt.P("fixture.go:929:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__elem_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:937:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func ctrl_2__ref_big() string {rt.P("fixture.go:950:6 ctrl_2__ref_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:958:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:962:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__ref_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:971:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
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
	"flow_sortfunc_moved_string__call": flow_sortfunc_moved_string__call,
	"flow_sortfunc_moved_string__generic": flow_sortfunc_moved_string__generic,
	"flow_sortfunc_moved_string__file": flow_sortfunc_moved_string__file,
	"flow_sortfunc_moved_string__pkg": flow_sortfunc_moved_string__pkg,
	"flow_sortfunc_moved_string__closure": flow_sortfunc_moved_string__closure,
	"flow_sortfunc_moved_string__iface": flow_sortfunc_moved_string__iface,
	"flow_sortfunc_moved_string__field": flow_sortfunc_moved_string__field,
	"flow_sortfunc_moved_string__elem": flow_sortfunc_moved_string__elem,
	"flow_sortfunc_moved_string__ref": flow_sortfunc_moved_string__ref,
	"ctrl_2__call": ctrl_2__call,
	"ctrl_2__generic": ctrl_2__generic,
	"ctrl_2__file": ctrl_2__file,
	"ctrl_2__pkg": ctrl_2__pkg,
	"ctrl_2__closure": ctrl_2__closure,
	"ctrl_2__iface": ctrl_2__iface,
	"ctrl_2__field": ctrl_2__field,
	"ctrl_2__elem": ctrl_2__elem,
	"ctrl_2__ref": ctrl_2__ref,
}
