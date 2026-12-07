package main

import (
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_indexfunc_predicate__call_neg(v int) bool {rt.P("fixture.go:15:6 flow_indexfunc_predicate__call_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__call_seven() int {rt.P("fixture.go:22:6 flow_indexfunc_predicate__call_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:30:6 ctxCallI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__call_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:35:27 func-lit")
		return flow_indexfunc_predicate__call_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate__call() {rt.P("fixture.go:41:6 flow_indexfunc_predicate__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_indexfunc_predicate__generic_neg(v int) bool {rt.P("fixture.go:46:6 flow_indexfunc_predicate__generic_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__generic_seven() int {rt.P("fixture.go:53:6 flow_indexfunc_predicate__generic_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func flow_indexfunc_predicate__generic() {rt.P("fixture.go:61:6 flow_indexfunc_predicate__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:66:6 ctxGenI")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__generic_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:72:27 func-lit")
		return flow_indexfunc_predicate__generic_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate__closure_neg(v int) bool {rt.P("fixture.go:78:6 flow_indexfunc_predicate__closure_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__closure_seven() int {rt.P("fixture.go:85:6 flow_indexfunc_predicate__closure_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func flow_indexfunc_predicate__closure() {rt.P("fixture.go:93:6 flow_indexfunc_predicate__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:95:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := []int{flow_indexfunc_predicate__closure_seven(), x}
		i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:100:28 func-lit")
			return flow_indexfunc_predicate__closure_neg(v)
		})
		sink(i)
	}
	ctxCl()
}

func flow_indexfunc_predicate__iface_neg(v int) bool {rt.P("fixture.go:108:6 flow_indexfunc_predicate__iface_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__iface_seven() int {rt.P("fixture.go:115:6 flow_indexfunc_predicate__iface_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:127:17 ctxImplI.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__iface_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:132:27 func-lit")
		return flow_indexfunc_predicate__iface_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate__iface() {rt.P("fixture.go:138:6 flow_indexfunc_predicate__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

func flow_indexfunc_predicate__field_neg(v int) bool {rt.P("fixture.go:144:6 flow_indexfunc_predicate__field_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__field_seven() int {rt.P("fixture.go:151:6 flow_indexfunc_predicate__field_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxBoxI struct{ f int }

func flow_indexfunc_predicate__field() {rt.P("fixture.go:161:6 flow_indexfunc_predicate__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__field_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:170:27 func-lit")
		return flow_indexfunc_predicate__field_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate__elem_neg(v int) bool {rt.P("fixture.go:176:6 flow_indexfunc_predicate__elem_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__elem_seven() int {rt.P("fixture.go:183:6 flow_indexfunc_predicate__elem_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func flow_indexfunc_predicate__elem() {rt.P("fixture.go:191:6 flow_indexfunc_predicate__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__elem_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:199:27 func-lit")
		return flow_indexfunc_predicate__elem_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate__ref_neg(v int) bool {rt.P("fixture.go:205:6 flow_indexfunc_predicate__ref_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__ref_seven() int {rt.P("fixture.go:212:6 flow_indexfunc_predicate__ref_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:220:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_indexfunc_predicate__ref() {rt.P("fixture.go:224:6 flow_indexfunc_predicate__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__ref_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:233:27 func-lit")
		return flow_indexfunc_predicate__ref_neg(v)
	})
	sink(i)
}

func ctrl_1__call_neg(v int) bool {rt.P("fixture.go:239:6 ctrl_1__call_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__call_seven() int {rt.P("fixture.go:246:6 ctrl_1__call_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:254:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__call_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:259:27 func-lit")
		return ctrl_1__call_neg(v)
	})
	sink(i)
}

func ctrl_1__call() {rt.P("fixture.go:265:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_neg(v int) bool {rt.P("fixture.go:270:6 ctrl_1__generic_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__generic_seven() int {rt.P("fixture.go:277:6 ctrl_1__generic_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:285:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:290:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__generic_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:296:27 func-lit")
		return ctrl_1__generic_neg(v)
	})
	sink(i)
}

func ctrl_1__closure_neg(v int) bool {rt.P("fixture.go:302:6 ctrl_1__closure_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__closure_seven() int {rt.P("fixture.go:309:6 ctrl_1__closure_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:317:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:319:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := []int{ctrl_1__closure_seven(), x}
		i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:324:28 func-lit")
			return ctrl_1__closure_neg(v)
		})
		sink(i)
	}
	ctxCl()
}

func ctrl_1__iface_neg(v int) bool {rt.P("fixture.go:332:6 ctrl_1__iface_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__iface_seven() int {rt.P("fixture.go:339:6 ctrl_1__iface_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:351:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__iface_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:356:27 func-lit")
		return ctrl_1__iface_neg(v)
	})
	sink(i)
}

func ctrl_1__iface() {rt.P("fixture.go:362:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_neg(v int) bool {rt.P("fixture.go:368:6 ctrl_1__field_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__field_seven() int {rt.P("fixture.go:375:6 ctrl_1__field_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:385:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__field_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:394:27 func-lit")
		return ctrl_1__field_neg(v)
	})
	sink(i)
}

func ctrl_1__elem_neg(v int) bool {rt.P("fixture.go:400:6 ctrl_1__elem_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__elem_seven() int {rt.P("fixture.go:407:6 ctrl_1__elem_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctrl_1__elem() {rt.P("fixture.go:415:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__elem_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:423:27 func-lit")
		return ctrl_1__elem_neg(v)
	})
	sink(i)
}

func ctrl_1__ref_neg(v int) bool {rt.P("fixture.go:429:6 ctrl_1__ref_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__ref_seven() int {rt.P("fixture.go:436:6 ctrl_1__ref_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:444:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:448:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__ref_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:457:27 func-lit")
		return ctrl_1__ref_neg(v)
	})
	sink(i)
}

var flowVariants = map[string]func(){
	"flow_indexfunc_predicate__call": flow_indexfunc_predicate__call,
	"flow_indexfunc_predicate__generic": flow_indexfunc_predicate__generic,
	"flow_indexfunc_predicate__closure": flow_indexfunc_predicate__closure,
	"flow_indexfunc_predicate__iface": flow_indexfunc_predicate__iface,
	"flow_indexfunc_predicate__field": flow_indexfunc_predicate__field,
	"flow_indexfunc_predicate__elem": flow_indexfunc_predicate__elem,
	"flow_indexfunc_predicate__ref": flow_indexfunc_predicate__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
