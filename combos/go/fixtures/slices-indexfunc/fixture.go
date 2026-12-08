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

func flow_indexfunc_predicate_string__call_neg(v string) bool {rt.P("fixture.go:514:6 flow_indexfunc_predicate_string__call_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string__call_seven() string {rt.P("fixture.go:521:6 flow_indexfunc_predicate_string__call_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctxCallSI(ctxSrc string) {rt.P("fixture.go:529:6 ctxCallSI")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_indexfunc_predicate_string__call_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:534:27 func-lit")
		return flow_indexfunc_predicate_string__call_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate_string__call() {rt.P("fixture.go:540:6 flow_indexfunc_predicate_string__call")
	ctxS := sourceString()
	ctxCallSI(ctxS)
}

func flow_indexfunc_predicate_string__generic_neg(v string) bool {rt.P("fixture.go:545:6 flow_indexfunc_predicate_string__generic_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string__generic_seven() string {rt.P("fixture.go:552:6 flow_indexfunc_predicate_string__generic_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func flow_indexfunc_predicate_string__generic() {rt.P("fixture.go:560:6 flow_indexfunc_predicate_string__generic")
	ctxS := sourceString()
	ctxGenSI(ctxS)
}

func ctxGenSI[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:565:6 ctxGenSI")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_indexfunc_predicate_string__generic_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:571:27 func-lit")
		return flow_indexfunc_predicate_string__generic_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate_string__file_neg(v string) bool {rt.P("fixture.go:577:6 flow_indexfunc_predicate_string__file_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string__file_seven() string {rt.P("fixture.go:584:6 flow_indexfunc_predicate_string__file_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func flow_indexfunc_predicate_string__file() {rt.P("fixture.go:592:6 flow_indexfunc_predicate_string__file")
	ctxS := sourceString()
	ctxFileSI(ctxS)
}

func flow_indexfunc_predicate_string__pkg() {rt.P("fixture.go:597:6 flow_indexfunc_predicate_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSI(ctxS)
}

func flow_indexfunc_predicate_string__closure_neg(v string) bool {rt.P("fixture.go:602:6 flow_indexfunc_predicate_string__closure_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string__closure_seven() string {rt.P("fixture.go:609:6 flow_indexfunc_predicate_string__closure_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func flow_indexfunc_predicate_string__closure() {rt.P("fixture.go:617:6 flow_indexfunc_predicate_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:619:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		s := []string{flow_indexfunc_predicate_string__closure_seven(), x}
		i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:624:28 func-lit")
			return flow_indexfunc_predicate_string__closure_neg(v)
		})
		sink(i)
	}
	ctxCl()
}

func flow_indexfunc_predicate_string__iface_neg(v string) bool {rt.P("fixture.go:632:6 flow_indexfunc_predicate_string__iface_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string__iface_seven() string {rt.P("fixture.go:639:6 flow_indexfunc_predicate_string__iface_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

type ctxRunnerSI interface{ Run(src string) }

type ctxImplSI struct{}

func (ctxImplSI) Run(ctxSrc string) {rt.P("fixture.go:651:18 ctxImplSI.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_indexfunc_predicate_string__iface_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:656:27 func-lit")
		return flow_indexfunc_predicate_string__iface_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate_string__iface() {rt.P("fixture.go:662:6 flow_indexfunc_predicate_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSI = ctxImplSI{}
	ctxR.Run(ctxS)
}

func flow_indexfunc_predicate_string__field_neg(v string) bool {rt.P("fixture.go:668:6 flow_indexfunc_predicate_string__field_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string__field_seven() string {rt.P("fixture.go:675:6 flow_indexfunc_predicate_string__field_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

type ctxBoxSI struct{ f string }

func flow_indexfunc_predicate_string__field() {rt.P("fixture.go:685:6 flow_indexfunc_predicate_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_indexfunc_predicate_string__field_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:694:27 func-lit")
		return flow_indexfunc_predicate_string__field_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate_string__elem_neg(v string) bool {rt.P("fixture.go:700:6 flow_indexfunc_predicate_string__elem_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string__elem_seven() string {rt.P("fixture.go:707:6 flow_indexfunc_predicate_string__elem_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func flow_indexfunc_predicate_string__elem() {rt.P("fixture.go:715:6 flow_indexfunc_predicate_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_indexfunc_predicate_string__elem_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:723:27 func-lit")
		return flow_indexfunc_predicate_string__elem_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate_string__ref_neg(v string) bool {rt.P("fixture.go:729:6 flow_indexfunc_predicate_string__ref_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string__ref_seven() string {rt.P("fixture.go:736:6 flow_indexfunc_predicate_string__ref_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctxStoreSI(ctxP *string, ctxV string) {rt.P("fixture.go:744:6 ctxStoreSI")
	*ctxP = ctxV
}

func flow_indexfunc_predicate_string__ref() {rt.P("fixture.go:748:6 flow_indexfunc_predicate_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_indexfunc_predicate_string__ref_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:757:27 func-lit")
		return flow_indexfunc_predicate_string__ref_neg(v)
	})
	sink(i)
}

func ctrl_2__call_neg(v string) bool {rt.P("fixture.go:763:6 ctrl_2__call_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2__call_seven() string {rt.P("fixture.go:770:6 ctrl_2__call_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:778:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__call_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:783:27 func-lit")
		return ctrl_2__call_neg(v)
	})
	sink(i)
}

func ctrl_2__call() {rt.P("fixture.go:789:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic_neg(v string) bool {rt.P("fixture.go:794:6 ctrl_2__generic_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2__generic_seven() string {rt.P("fixture.go:801:6 ctrl_2__generic_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctrl_2__generic() {rt.P("fixture.go:809:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:814:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__generic_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:820:27 func-lit")
		return ctrl_2__generic_neg(v)
	})
	sink(i)
}

func ctrl_2__file_neg(v string) bool {rt.P("fixture.go:826:6 ctrl_2__file_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2__file_seven() string {rt.P("fixture.go:833:6 ctrl_2__file_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctrl_2__file() {rt.P("fixture.go:841:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:846:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure_neg(v string) bool {rt.P("fixture.go:851:6 ctrl_2__closure_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2__closure_seven() string {rt.P("fixture.go:858:6 ctrl_2__closure_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctrl_2__closure() {rt.P("fixture.go:866:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:868:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		s := []string{ctrl_2__closure_seven(), x}
		i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:873:28 func-lit")
			return ctrl_2__closure_neg(v)
		})
		sink(i)
	}
	ctxCl()
}

func ctrl_2__iface_neg(v string) bool {rt.P("fixture.go:881:6 ctrl_2__iface_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2__iface_seven() string {rt.P("fixture.go:888:6 ctrl_2__iface_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:900:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__iface_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:905:27 func-lit")
		return ctrl_2__iface_neg(v)
	})
	sink(i)
}

func ctrl_2__iface() {rt.P("fixture.go:911:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func ctrl_2__field_neg(v string) bool {rt.P("fixture.go:917:6 ctrl_2__field_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2__field_seven() string {rt.P("fixture.go:924:6 ctrl_2__field_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:934:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__field_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:943:27 func-lit")
		return ctrl_2__field_neg(v)
	})
	sink(i)
}

func ctrl_2__elem_neg(v string) bool {rt.P("fixture.go:949:6 ctrl_2__elem_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2__elem_seven() string {rt.P("fixture.go:956:6 ctrl_2__elem_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctrl_2__elem() {rt.P("fixture.go:964:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__elem_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:972:27 func-lit")
		return ctrl_2__elem_neg(v)
	})
	sink(i)
}

func ctrl_2__ref_neg(v string) bool {rt.P("fixture.go:978:6 ctrl_2__ref_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2__ref_seven() string {rt.P("fixture.go:985:6 ctrl_2__ref_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:993:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:997:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__ref_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:1006:27 func-lit")
		return ctrl_2__ref_neg(v)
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
	"flow_indexfunc_predicate_string__call": flow_indexfunc_predicate_string__call,
	"flow_indexfunc_predicate_string__generic": flow_indexfunc_predicate_string__generic,
	"flow_indexfunc_predicate_string__file": flow_indexfunc_predicate_string__file,
	"flow_indexfunc_predicate_string__pkg": flow_indexfunc_predicate_string__pkg,
	"flow_indexfunc_predicate_string__closure": flow_indexfunc_predicate_string__closure,
	"flow_indexfunc_predicate_string__iface": flow_indexfunc_predicate_string__iface,
	"flow_indexfunc_predicate_string__field": flow_indexfunc_predicate_string__field,
	"flow_indexfunc_predicate_string__elem": flow_indexfunc_predicate_string__elem,
	"flow_indexfunc_predicate_string__ref": flow_indexfunc_predicate_string__ref,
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
