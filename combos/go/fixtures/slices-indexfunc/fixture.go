package main

import (
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/slices-indexfunc/carrier"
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

func ctxCallI(ctxSrc int) {rt.P("fixture.go:31:6 ctxCallI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__call_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:36:27 func-lit")
		return flow_indexfunc_predicate__call_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate__call() {rt.P("fixture.go:42:6 flow_indexfunc_predicate__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_indexfunc_predicate__generic_neg(v int) bool {rt.P("fixture.go:47:6 flow_indexfunc_predicate__generic_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__generic_seven() int {rt.P("fixture.go:54:6 flow_indexfunc_predicate__generic_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func flow_indexfunc_predicate__generic() {rt.P("fixture.go:62:6 flow_indexfunc_predicate__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:67:6 ctxGenI")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__generic_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:73:27 func-lit")
		return flow_indexfunc_predicate__generic_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate__file_neg(v int) bool {rt.P("fixture.go:79:6 flow_indexfunc_predicate__file_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__file_seven() int {rt.P("fixture.go:86:6 flow_indexfunc_predicate__file_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func flow_indexfunc_predicate__file() {rt.P("fixture.go:94:6 flow_indexfunc_predicate__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_indexfunc_predicate__pkg() {rt.P("fixture.go:99:6 flow_indexfunc_predicate__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_indexfunc_predicate__closure_neg(v int) bool {rt.P("fixture.go:104:6 flow_indexfunc_predicate__closure_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__closure_seven() int {rt.P("fixture.go:111:6 flow_indexfunc_predicate__closure_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func flow_indexfunc_predicate__closure() {rt.P("fixture.go:119:6 flow_indexfunc_predicate__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:121:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := []int{flow_indexfunc_predicate__closure_seven(), x}
		i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:126:28 func-lit")
			return flow_indexfunc_predicate__closure_neg(v)
		})
		sink(i)
	}
	ctxCl()
}

func flow_indexfunc_predicate__iface_neg(v int) bool {rt.P("fixture.go:134:6 flow_indexfunc_predicate__iface_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__iface_seven() int {rt.P("fixture.go:141:6 flow_indexfunc_predicate__iface_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:153:17 ctxImplI.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__iface_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:158:27 func-lit")
		return flow_indexfunc_predicate__iface_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate__iface() {rt.P("fixture.go:164:6 flow_indexfunc_predicate__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

func flow_indexfunc_predicate__field_neg(v int) bool {rt.P("fixture.go:170:6 flow_indexfunc_predicate__field_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__field_seven() int {rt.P("fixture.go:177:6 flow_indexfunc_predicate__field_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxBoxI struct{ f int }

func flow_indexfunc_predicate__field() {rt.P("fixture.go:187:6 flow_indexfunc_predicate__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__field_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:196:27 func-lit")
		return flow_indexfunc_predicate__field_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate__elem_neg(v int) bool {rt.P("fixture.go:202:6 flow_indexfunc_predicate__elem_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__elem_seven() int {rt.P("fixture.go:209:6 flow_indexfunc_predicate__elem_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func flow_indexfunc_predicate__elem() {rt.P("fixture.go:217:6 flow_indexfunc_predicate__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__elem_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:225:27 func-lit")
		return flow_indexfunc_predicate__elem_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate__ref_neg(v int) bool {rt.P("fixture.go:231:6 flow_indexfunc_predicate__ref_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__ref_seven() int {rt.P("fixture.go:238:6 flow_indexfunc_predicate__ref_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:246:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_indexfunc_predicate__ref() {rt.P("fixture.go:250:6 flow_indexfunc_predicate__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__ref_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:259:27 func-lit")
		return flow_indexfunc_predicate__ref_neg(v)
	})
	sink(i)
}

func ctrl_1__call_neg(v int) bool {rt.P("fixture.go:265:6 ctrl_1__call_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__call_seven() int {rt.P("fixture.go:272:6 ctrl_1__call_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:280:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__call_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:285:27 func-lit")
		return ctrl_1__call_neg(v)
	})
	sink(i)
}

func ctrl_1__call() {rt.P("fixture.go:291:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_neg(v int) bool {rt.P("fixture.go:296:6 ctrl_1__generic_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__generic_seven() int {rt.P("fixture.go:303:6 ctrl_1__generic_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:311:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:316:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__generic_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:322:27 func-lit")
		return ctrl_1__generic_neg(v)
	})
	sink(i)
}

func ctrl_1__file_neg(v int) bool {rt.P("fixture.go:328:6 ctrl_1__file_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__file_seven() int {rt.P("fixture.go:335:6 ctrl_1__file_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctrl_1__file() {rt.P("fixture.go:343:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:348:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_neg(v int) bool {rt.P("fixture.go:353:6 ctrl_1__closure_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__closure_seven() int {rt.P("fixture.go:360:6 ctrl_1__closure_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:368:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:370:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := []int{ctrl_1__closure_seven(), x}
		i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:375:28 func-lit")
			return ctrl_1__closure_neg(v)
		})
		sink(i)
	}
	ctxCl()
}

func ctrl_1__iface_neg(v int) bool {rt.P("fixture.go:383:6 ctrl_1__iface_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__iface_seven() int {rt.P("fixture.go:390:6 ctrl_1__iface_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:402:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__iface_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:407:27 func-lit")
		return ctrl_1__iface_neg(v)
	})
	sink(i)
}

func ctrl_1__iface() {rt.P("fixture.go:413:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_neg(v int) bool {rt.P("fixture.go:419:6 ctrl_1__field_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__field_seven() int {rt.P("fixture.go:426:6 ctrl_1__field_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:436:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__field_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:445:27 func-lit")
		return ctrl_1__field_neg(v)
	})
	sink(i)
}

func ctrl_1__elem_neg(v int) bool {rt.P("fixture.go:451:6 ctrl_1__elem_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__elem_seven() int {rt.P("fixture.go:458:6 ctrl_1__elem_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctrl_1__elem() {rt.P("fixture.go:466:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__elem_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:474:27 func-lit")
		return ctrl_1__elem_neg(v)
	})
	sink(i)
}

func ctrl_1__ref_neg(v int) bool {rt.P("fixture.go:480:6 ctrl_1__ref_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__ref_seven() int {rt.P("fixture.go:487:6 ctrl_1__ref_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:495:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:499:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__ref_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:508:27 func-lit")
		return ctrl_1__ref_neg(v)
	})
	sink(i)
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
