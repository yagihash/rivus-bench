package main

import (
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/slices-indexfunc/carrier"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_indexfunc_predicate__call_neg(v int) bool {rt.P("fixture.go:16:6 flow_indexfunc_predicate__call_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__call_seven() int {rt.P("fixture.go:23:6 flow_indexfunc_predicate__call_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:31:6 ctxCallI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__call_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:36:27 func-lit")
		return flow_indexfunc_predicate__call_neg(v)
	})
	return i
}

func flow_indexfunc_predicate__call() {rt.P("fixture.go:42:6 flow_indexfunc_predicate__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_indexfunc_predicate__generic_neg(v int) bool {rt.P("fixture.go:48:6 flow_indexfunc_predicate__generic_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__generic_seven() int {rt.P("fixture.go:55:6 flow_indexfunc_predicate__generic_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func flow_indexfunc_predicate__generic() {rt.P("fixture.go:63:6 flow_indexfunc_predicate__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:69:6 ctxGenI")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__generic_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:75:27 func-lit")
		return flow_indexfunc_predicate__generic_neg(v)
	})
	return i
}

func flow_indexfunc_predicate__file_neg(v int) bool {rt.P("fixture.go:81:6 flow_indexfunc_predicate__file_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__file_seven() int {rt.P("fixture.go:88:6 flow_indexfunc_predicate__file_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func flow_indexfunc_predicate__file() {rt.P("fixture.go:96:6 flow_indexfunc_predicate__file")
	ctxS := source()
	ctxR := ctxFileI(ctxS)
	sink(ctxR)
}

func flow_indexfunc_predicate__pkg() {rt.P("fixture.go:102:6 flow_indexfunc_predicate__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgI(ctxS)
	sink(ctxR)
}

func flow_indexfunc_predicate__closure_neg(v int) bool {rt.P("fixture.go:108:6 flow_indexfunc_predicate__closure_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__closure_seven() int {rt.P("fixture.go:115:6 flow_indexfunc_predicate__closure_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func flow_indexfunc_predicate__closure() {rt.P("fixture.go:123:6 flow_indexfunc_predicate__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:125:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := []int{flow_indexfunc_predicate__closure_seven(), x}
		i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:130:28 func-lit")
			return flow_indexfunc_predicate__closure_neg(v)
		})
		return i
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_indexfunc_predicate__iface_neg(v int) bool {rt.P("fixture.go:139:6 flow_indexfunc_predicate__iface_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__iface_seven() int {rt.P("fixture.go:146:6 flow_indexfunc_predicate__iface_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:158:17 ctxImplI.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__iface_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:163:27 func-lit")
		return flow_indexfunc_predicate__iface_neg(v)
	})
	return i
}

func flow_indexfunc_predicate__iface() {rt.P("fixture.go:169:6 flow_indexfunc_predicate__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_indexfunc_predicate__field_neg(v int) bool {rt.P("fixture.go:176:6 flow_indexfunc_predicate__field_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__field_seven() int {rt.P("fixture.go:183:6 flow_indexfunc_predicate__field_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:193:22 ctxBoxI.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__field_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:198:27 func-lit")
		return flow_indexfunc_predicate__field_neg(v)
	})
	ctxB.f = i
}

func flow_indexfunc_predicate__field() {rt.P("fixture.go:204:6 flow_indexfunc_predicate__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_indexfunc_predicate__elem_neg(v int) bool {rt.P("fixture.go:212:6 flow_indexfunc_predicate__elem_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__elem_seven() int {rt.P("fixture.go:219:6 flow_indexfunc_predicate__elem_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:227:6 ctxElemI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__elem_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:232:27 func-lit")
		return flow_indexfunc_predicate__elem_neg(v)
	})
	return []int{i}
}

func flow_indexfunc_predicate__elem() {rt.P("fixture.go:238:6 flow_indexfunc_predicate__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_indexfunc_predicate__ref_neg(v int) bool {rt.P("fixture.go:245:6 flow_indexfunc_predicate__ref_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__ref_seven() int {rt.P("fixture.go:252:6 flow_indexfunc_predicate__ref_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:260:6 ctxOutI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__ref_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:265:27 func-lit")
		return flow_indexfunc_predicate__ref_neg(v)
	})
	*ctxO = i
}

func flow_indexfunc_predicate__ref() {rt.P("fixture.go:271:6 flow_indexfunc_predicate__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_neg(v int) bool {rt.P("fixture.go:279:6 ctrl_1__call_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__call_seven() int {rt.P("fixture.go:286:6 ctrl_1__call_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:294:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__call_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:299:27 func-lit")
		return ctrl_1__call_neg(v)
	})
	return i
}

func ctrl_1__call() {rt.P("fixture.go:305:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_neg(v int) bool {rt.P("fixture.go:311:6 ctrl_1__generic_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__generic_seven() int {rt.P("fixture.go:318:6 ctrl_1__generic_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:326:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:332:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__generic_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:338:27 func-lit")
		return ctrl_1__generic_neg(v)
	})
	return i
}

func ctrl_1__file_neg(v int) bool {rt.P("fixture.go:344:6 ctrl_1__file_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__file_seven() int {rt.P("fixture.go:351:6 ctrl_1__file_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctrl_1__file() {rt.P("fixture.go:359:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:365:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure_neg(v int) bool {rt.P("fixture.go:371:6 ctrl_1__closure_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__closure_seven() int {rt.P("fixture.go:378:6 ctrl_1__closure_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:386:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:388:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := []int{ctrl_1__closure_seven(), x}
		i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:393:28 func-lit")
			return ctrl_1__closure_neg(v)
		})
		return i
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_neg(v int) bool {rt.P("fixture.go:402:6 ctrl_1__iface_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__iface_seven() int {rt.P("fixture.go:409:6 ctrl_1__iface_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:421:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__iface_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:426:27 func-lit")
		return ctrl_1__iface_neg(v)
	})
	return i
}

func ctrl_1__iface() {rt.P("fixture.go:432:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_neg(v int) bool {rt.P("fixture.go:439:6 ctrl_1__field_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__field_seven() int {rt.P("fixture.go:446:6 ctrl_1__field_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:456:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__field_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:461:27 func-lit")
		return ctrl_1__field_neg(v)
	})
	ctxB.f = i
}

func ctrl_1__field() {rt.P("fixture.go:467:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_neg(v int) bool {rt.P("fixture.go:475:6 ctrl_1__elem_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__elem_seven() int {rt.P("fixture.go:482:6 ctrl_1__elem_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:490:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__elem_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:495:27 func-lit")
		return ctrl_1__elem_neg(v)
	})
	return []int{i}
}

func ctrl_1__elem() {rt.P("fixture.go:501:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_neg(v int) bool {rt.P("fixture.go:508:6 ctrl_1__ref_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__ref_seven() int {rt.P("fixture.go:515:6 ctrl_1__ref_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:523:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__ref_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:528:27 func-lit")
		return ctrl_1__ref_neg(v)
	})
	*ctxO = i
}

func ctrl_1__ref() {rt.P("fixture.go:534:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_indexfunc_predicate__call": flow_indexfunc_predicate__call,
	"flow_indexfunc_predicate__generic": flow_indexfunc_predicate__generic,
	"flow_indexfunc_predicate__file": flow_indexfunc_predicate__file,
	"flow_indexfunc_predicate__pkg": flow_indexfunc_predicate__pkg,
	"flow_indexfunc_predicate__closure": flow_indexfunc_predicate__closure,
	"flow_indexfunc_predicate__iface": flow_indexfunc_predicate__iface,
	"flow_indexfunc_predicate__field": flow_indexfunc_predicate__field,
	"flow_indexfunc_predicate__elem": flow_indexfunc_predicate__elem,
	"flow_indexfunc_predicate__ref": flow_indexfunc_predicate__ref,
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
