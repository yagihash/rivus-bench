package main

import (
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_slice_moved__call_big() int {rt.P("fixture.go:15:6 flow_slice_moved__call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:23:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__call_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:28:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func flow_slice_moved__call() {rt.P("fixture.go:35:6 flow_slice_moved__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_slice_moved__generic_big() int {rt.P("fixture.go:40:6 flow_slice_moved__generic_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_slice_moved__generic() {rt.P("fixture.go:48:6 flow_slice_moved__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:53:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__generic_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:59:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func flow_slice_moved__closure_big() int {rt.P("fixture.go:66:6 flow_slice_moved__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_slice_moved__closure() {rt.P("fixture.go:74:6 flow_slice_moved__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:76:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := []int{flow_slice_moved__closure_big(), x}
		sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:81:17 func-lit")
			return s[i] < s[j]
		})
		r := s[0]
		sink(r)
	}
	ctxCl()
}

func flow_slice_moved__iface_big() int {rt.P("fixture.go:90:6 flow_slice_moved__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:102:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__iface_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:107:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func flow_slice_moved__iface() {rt.P("fixture.go:114:6 flow_slice_moved__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_slice_moved__field_big() int {rt.P("fixture.go:120:6 flow_slice_moved__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxE struct{ f int }

func flow_slice_moved__field() {rt.P("fixture.go:130:6 flow_slice_moved__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__field_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:139:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func flow_slice_moved__elem_big() int {rt.P("fixture.go:146:6 flow_slice_moved__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_slice_moved__elem() {rt.P("fixture.go:154:6 flow_slice_moved__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__elem_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:162:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func flow_slice_moved__ref_big() int {rt.P("fixture.go:169:6 flow_slice_moved__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:177:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_slice_moved__ref() {rt.P("fixture.go:181:6 flow_slice_moved__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__ref_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:190:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1__call_big() int {rt.P("fixture.go:197:6 ctrl_1__call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:205:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__call_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:210:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:217:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_big() int {rt.P("fixture.go:222:6 ctrl_1__generic_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:230:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:235:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__generic_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:241:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1__closure_big() int {rt.P("fixture.go:248:6 ctrl_1__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:256:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:258:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := []int{ctrl_1__closure_big(), x}
		sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:263:17 func-lit")
			return s[i] < s[j]
		})
		r := s[0]
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_big() int {rt.P("fixture.go:272:6 ctrl_1__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:284:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__iface_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:289:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:296:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_big() int {rt.P("fixture.go:302:6 ctrl_1__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:312:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__field_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:321:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1__elem_big() int {rt.P("fixture.go:328:6 ctrl_1__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__elem() {rt.P("fixture.go:336:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__elem_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:344:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1__ref_big() int {rt.P("fixture.go:351:6 ctrl_1__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:359:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:363:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__ref_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:372:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_slice_moved__call": flow_slice_moved__call,
	"flow_slice_moved__generic": flow_slice_moved__generic,
	"flow_slice_moved__closure": flow_slice_moved__closure,
	"flow_slice_moved__iface": flow_slice_moved__iface,
	"flow_slice_moved__field": flow_slice_moved__field,
	"flow_slice_moved__elem": flow_slice_moved__elem,
	"flow_slice_moved__ref": flow_slice_moved__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
