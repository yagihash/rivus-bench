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

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:30:6 ctxCallI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__call_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:35:27 func-lit")
		return flow_indexfunc_predicate__call_neg(v)
	})
	return i
}

func flow_indexfunc_predicate__call() {rt.P("fixture.go:41:6 flow_indexfunc_predicate__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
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
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:68:6 ctxGenI")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__generic_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:74:27 func-lit")
		return flow_indexfunc_predicate__generic_neg(v)
	})
	return i
}

func flow_indexfunc_predicate__closure_neg(v int) bool {rt.P("fixture.go:80:6 flow_indexfunc_predicate__closure_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__closure_seven() int {rt.P("fixture.go:87:6 flow_indexfunc_predicate__closure_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func flow_indexfunc_predicate__closure() {rt.P("fixture.go:95:6 flow_indexfunc_predicate__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:97:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := []int{flow_indexfunc_predicate__closure_seven(), x}
		i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:102:28 func-lit")
			return flow_indexfunc_predicate__closure_neg(v)
		})
		return i
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_indexfunc_predicate__iface_neg(v int) bool {rt.P("fixture.go:111:6 flow_indexfunc_predicate__iface_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__iface_seven() int {rt.P("fixture.go:118:6 flow_indexfunc_predicate__iface_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:130:17 ctxImplI.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__iface_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:135:27 func-lit")
		return flow_indexfunc_predicate__iface_neg(v)
	})
	return i
}

func flow_indexfunc_predicate__iface() {rt.P("fixture.go:141:6 flow_indexfunc_predicate__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_indexfunc_predicate__field_neg(v int) bool {rt.P("fixture.go:148:6 flow_indexfunc_predicate__field_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__field_seven() int {rt.P("fixture.go:155:6 flow_indexfunc_predicate__field_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:165:22 ctxBoxI.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__field_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:170:27 func-lit")
		return flow_indexfunc_predicate__field_neg(v)
	})
	ctxB.f = i
}

func flow_indexfunc_predicate__field() {rt.P("fixture.go:176:6 flow_indexfunc_predicate__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_indexfunc_predicate__elem_neg(v int) bool {rt.P("fixture.go:184:6 flow_indexfunc_predicate__elem_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__elem_seven() int {rt.P("fixture.go:191:6 flow_indexfunc_predicate__elem_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:199:6 ctxElemI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__elem_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:204:27 func-lit")
		return flow_indexfunc_predicate__elem_neg(v)
	})
	return []int{i}
}

func flow_indexfunc_predicate__elem() {rt.P("fixture.go:210:6 flow_indexfunc_predicate__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_indexfunc_predicate__ref_neg(v int) bool {rt.P("fixture.go:217:6 flow_indexfunc_predicate__ref_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__ref_seven() int {rt.P("fixture.go:224:6 flow_indexfunc_predicate__ref_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:232:6 ctxOutI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__ref_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:237:27 func-lit")
		return flow_indexfunc_predicate__ref_neg(v)
	})
	*ctxO = i
}

func flow_indexfunc_predicate__ref() {rt.P("fixture.go:243:6 flow_indexfunc_predicate__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_neg(v int) bool {rt.P("fixture.go:251:6 ctrl_1__call_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__call_seven() int {rt.P("fixture.go:258:6 ctrl_1__call_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:266:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__call_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:271:27 func-lit")
		return ctrl_1__call_neg(v)
	})
	return i
}

func ctrl_1__call() {rt.P("fixture.go:277:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_neg(v int) bool {rt.P("fixture.go:283:6 ctrl_1__generic_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__generic_seven() int {rt.P("fixture.go:290:6 ctrl_1__generic_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:298:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:304:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__generic_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:310:27 func-lit")
		return ctrl_1__generic_neg(v)
	})
	return i
}

func ctrl_1__closure_neg(v int) bool {rt.P("fixture.go:316:6 ctrl_1__closure_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__closure_seven() int {rt.P("fixture.go:323:6 ctrl_1__closure_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:331:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:333:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := []int{ctrl_1__closure_seven(), x}
		i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:338:28 func-lit")
			return ctrl_1__closure_neg(v)
		})
		return i
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_neg(v int) bool {rt.P("fixture.go:347:6 ctrl_1__iface_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__iface_seven() int {rt.P("fixture.go:354:6 ctrl_1__iface_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:366:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__iface_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:371:27 func-lit")
		return ctrl_1__iface_neg(v)
	})
	return i
}

func ctrl_1__iface() {rt.P("fixture.go:377:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_neg(v int) bool {rt.P("fixture.go:384:6 ctrl_1__field_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__field_seven() int {rt.P("fixture.go:391:6 ctrl_1__field_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:401:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__field_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:406:27 func-lit")
		return ctrl_1__field_neg(v)
	})
	ctxB.f = i
}

func ctrl_1__field() {rt.P("fixture.go:412:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_neg(v int) bool {rt.P("fixture.go:420:6 ctrl_1__elem_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__elem_seven() int {rt.P("fixture.go:427:6 ctrl_1__elem_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:435:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__elem_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:440:27 func-lit")
		return ctrl_1__elem_neg(v)
	})
	return []int{i}
}

func ctrl_1__elem() {rt.P("fixture.go:446:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_neg(v int) bool {rt.P("fixture.go:453:6 ctrl_1__ref_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__ref_seven() int {rt.P("fixture.go:460:6 ctrl_1__ref_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:468:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__ref_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:473:27 func-lit")
		return ctrl_1__ref_neg(v)
	})
	*ctxO = i
}

func ctrl_1__ref() {rt.P("fixture.go:479:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
