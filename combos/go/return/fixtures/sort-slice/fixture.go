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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:23:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__call_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:28:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	return r
}

func flow_slice_moved__call() {rt.P("fixture.go:35:6 flow_slice_moved__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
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
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:55:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__generic_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:61:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	return r
}

func flow_slice_moved__closure_big() int {rt.P("fixture.go:68:6 flow_slice_moved__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_slice_moved__closure() {rt.P("fixture.go:76:6 flow_slice_moved__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:78:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := []int{flow_slice_moved__closure_big(), x}
		sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:83:17 func-lit")
			return s[i] < s[j]
		})
		r := s[0]
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_slice_moved__iface_big() int {rt.P("fixture.go:93:6 flow_slice_moved__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:105:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__iface_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:110:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	return r
}

func flow_slice_moved__iface() {rt.P("fixture.go:117:6 flow_slice_moved__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_slice_moved__field_big() int {rt.P("fixture.go:124:6 flow_slice_moved__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:134:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__field_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:139:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	ctxB.f = r
}

func flow_slice_moved__field() {rt.P("fixture.go:146:6 flow_slice_moved__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_slice_moved__elem_big() int {rt.P("fixture.go:154:6 flow_slice_moved__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:162:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__elem_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:167:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	return []int{r}
}

func flow_slice_moved__elem() {rt.P("fixture.go:174:6 flow_slice_moved__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_slice_moved__ref_big() int {rt.P("fixture.go:181:6 flow_slice_moved__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:189:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__ref_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:194:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	*ctxO = r
}

func flow_slice_moved__ref() {rt.P("fixture.go:201:6 flow_slice_moved__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_big() int {rt.P("fixture.go:209:6 ctrl_1__call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:217:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__call_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:222:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	return r
}

func ctrl_1__call() {rt.P("fixture.go:229:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_big() int {rt.P("fixture.go:235:6 ctrl_1__generic_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:243:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:249:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__generic_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:255:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	return r
}

func ctrl_1__closure_big() int {rt.P("fixture.go:262:6 ctrl_1__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:270:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:272:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := []int{ctrl_1__closure_big(), x}
		sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:277:17 func-lit")
			return s[i] < s[j]
		})
		r := s[0]
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_big() int {rt.P("fixture.go:287:6 ctrl_1__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:299:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__iface_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:304:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:311:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_big() int {rt.P("fixture.go:318:6 ctrl_1__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:328:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__field_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:333:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:340:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_big() int {rt.P("fixture.go:348:6 ctrl_1__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:356:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__elem_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:361:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:368:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_big() int {rt.P("fixture.go:375:6 ctrl_1__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:383:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__ref_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:388:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:395:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
