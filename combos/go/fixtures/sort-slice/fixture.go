package main

import (
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/sort-slice/carrier"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_slice_moved__call_big() int {rt.P("fixture.go:16:6 flow_slice_moved__call_big")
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
	s := []int{flow_slice_moved__call_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:29:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func flow_slice_moved__call() {rt.P("fixture.go:36:6 flow_slice_moved__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_slice_moved__generic_big() int {rt.P("fixture.go:41:6 flow_slice_moved__generic_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_slice_moved__generic() {rt.P("fixture.go:49:6 flow_slice_moved__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:54:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__generic_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:60:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func flow_slice_moved__file_big() int {rt.P("fixture.go:67:6 flow_slice_moved__file_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_slice_moved__file() {rt.P("fixture.go:75:6 flow_slice_moved__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_slice_moved__pkg() {rt.P("fixture.go:80:6 flow_slice_moved__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_slice_moved__closure_big() int {rt.P("fixture.go:85:6 flow_slice_moved__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_slice_moved__closure() {rt.P("fixture.go:93:6 flow_slice_moved__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:95:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := []int{flow_slice_moved__closure_big(), x}
		sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:100:17 func-lit")
			return s[i] < s[j]
		})
		r := s[0]
		sink(r)
	}
	ctxCl()
}

func flow_slice_moved__iface_big() int {rt.P("fixture.go:109:6 flow_slice_moved__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:121:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__iface_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:126:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func flow_slice_moved__iface() {rt.P("fixture.go:133:6 flow_slice_moved__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_slice_moved__field_big() int {rt.P("fixture.go:139:6 flow_slice_moved__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxE struct{ f int }

func flow_slice_moved__field() {rt.P("fixture.go:149:6 flow_slice_moved__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__field_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:158:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func flow_slice_moved__elem_big() int {rt.P("fixture.go:165:6 flow_slice_moved__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_slice_moved__elem() {rt.P("fixture.go:173:6 flow_slice_moved__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__elem_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:181:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func flow_slice_moved__ref_big() int {rt.P("fixture.go:188:6 flow_slice_moved__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:196:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_slice_moved__ref() {rt.P("fixture.go:200:6 flow_slice_moved__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__ref_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:209:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1__call_big() int {rt.P("fixture.go:216:6 ctrl_1__call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:224:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__call_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:229:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:236:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_big() int {rt.P("fixture.go:241:6 ctrl_1__generic_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:249:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:254:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__generic_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:260:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1__file_big() int {rt.P("fixture.go:267:6 ctrl_1__file_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__file() {rt.P("fixture.go:275:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:280:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_big() int {rt.P("fixture.go:285:6 ctrl_1__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:293:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:295:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := []int{ctrl_1__closure_big(), x}
		sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:300:17 func-lit")
			return s[i] < s[j]
		})
		r := s[0]
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_big() int {rt.P("fixture.go:309:6 ctrl_1__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:321:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__iface_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:326:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:333:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_big() int {rt.P("fixture.go:339:6 ctrl_1__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:349:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__field_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:358:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1__elem_big() int {rt.P("fixture.go:365:6 ctrl_1__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__elem() {rt.P("fixture.go:373:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__elem_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:381:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1__ref_big() int {rt.P("fixture.go:388:6 ctrl_1__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:396:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:400:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__ref_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:409:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_slice_moved__call": flow_slice_moved__call,
	"flow_slice_moved__generic": flow_slice_moved__generic,
	"flow_slice_moved__file": flow_slice_moved__file,
	"flow_slice_moved__pkg": flow_slice_moved__pkg,
	"flow_slice_moved__closure": flow_slice_moved__closure,
	"flow_slice_moved__iface": flow_slice_moved__iface,
	"flow_slice_moved__field": flow_slice_moved__field,
	"flow_slice_moved__elem": flow_slice_moved__elem,
	"flow_slice_moved__ref": flow_slice_moved__ref,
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
