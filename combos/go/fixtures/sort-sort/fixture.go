package main

import (
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_sort_moved__call_by []int

func (s flow_sort_moved__call_by) Len() int {rt.P("fixture.go:17:35 flow_sort_moved__call_by.Len")
	return len(s)
}

func (s flow_sort_moved__call_by) Less(i, j int) bool {rt.P("fixture.go:21:35 flow_sort_moved__call_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__call_by) Swap(i, j int) {rt.P("fixture.go:25:35 flow_sort_moved__call_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__call_big() int {rt.P("fixture.go:29:6 flow_sort_moved__call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:37:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__call_big(), x}
	b := flow_sort_moved__call_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func flow_sort_moved__call() {rt.P("fixture.go:48:6 flow_sort_moved__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flow_sort_moved__generic_by []int

func (s flow_sort_moved__generic_by) Len() int {rt.P("fixture.go:55:38 flow_sort_moved__generic_by.Len")
	return len(s)
}

func (s flow_sort_moved__generic_by) Less(i, j int) bool {rt.P("fixture.go:59:38 flow_sort_moved__generic_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__generic_by) Swap(i, j int) {rt.P("fixture.go:63:38 flow_sort_moved__generic_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__generic_big() int {rt.P("fixture.go:67:6 flow_sort_moved__generic_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sort_moved__generic() {rt.P("fixture.go:75:6 flow_sort_moved__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:80:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__generic_big(), x}
	b := flow_sort_moved__generic_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

type flow_sort_moved__closure_by []int

func (s flow_sort_moved__closure_by) Len() int {rt.P("fixture.go:94:38 flow_sort_moved__closure_by.Len")
	return len(s)
}

func (s flow_sort_moved__closure_by) Less(i, j int) bool {rt.P("fixture.go:98:38 flow_sort_moved__closure_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__closure_by) Swap(i, j int) {rt.P("fixture.go:102:38 flow_sort_moved__closure_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__closure_big() int {rt.P("fixture.go:106:6 flow_sort_moved__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sort_moved__closure() {rt.P("fixture.go:114:6 flow_sort_moved__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:116:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := []int{flow_sort_moved__closure_big(), x}
		b := flow_sort_moved__closure_by(s)
		sort.Sort(b)
		r := s[0]
		sink(r)
	}
	ctxCl()
}

type flow_sort_moved__iface_by []int

func (s flow_sort_moved__iface_by) Len() int {rt.P("fixture.go:131:36 flow_sort_moved__iface_by.Len")
	return len(s)
}

func (s flow_sort_moved__iface_by) Less(i, j int) bool {rt.P("fixture.go:135:36 flow_sort_moved__iface_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__iface_by) Swap(i, j int) {rt.P("fixture.go:139:36 flow_sort_moved__iface_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__iface_big() int {rt.P("fixture.go:143:6 flow_sort_moved__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:155:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__iface_big(), x}
	b := flow_sort_moved__iface_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func flow_sort_moved__iface() {rt.P("fixture.go:166:6 flow_sort_moved__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_sort_moved__field_by []int

func (s flow_sort_moved__field_by) Len() int {rt.P("fixture.go:174:36 flow_sort_moved__field_by.Len")
	return len(s)
}

func (s flow_sort_moved__field_by) Less(i, j int) bool {rt.P("fixture.go:178:36 flow_sort_moved__field_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__field_by) Swap(i, j int) {rt.P("fixture.go:182:36 flow_sort_moved__field_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__field_big() int {rt.P("fixture.go:186:6 flow_sort_moved__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxE struct{ f int }

func flow_sort_moved__field() {rt.P("fixture.go:196:6 flow_sort_moved__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__field_big(), x}
	b := flow_sort_moved__field_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

type flow_sort_moved__elem_by []int

func (s flow_sort_moved__elem_by) Len() int {rt.P("fixture.go:213:35 flow_sort_moved__elem_by.Len")
	return len(s)
}

func (s flow_sort_moved__elem_by) Less(i, j int) bool {rt.P("fixture.go:217:35 flow_sort_moved__elem_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__elem_by) Swap(i, j int) {rt.P("fixture.go:221:35 flow_sort_moved__elem_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__elem_big() int {rt.P("fixture.go:225:6 flow_sort_moved__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sort_moved__elem() {rt.P("fixture.go:233:6 flow_sort_moved__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__elem_big(), x}
	b := flow_sort_moved__elem_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

type flow_sort_moved__ref_by []int

func (s flow_sort_moved__ref_by) Len() int {rt.P("fixture.go:249:34 flow_sort_moved__ref_by.Len")
	return len(s)
}

func (s flow_sort_moved__ref_by) Less(i, j int) bool {rt.P("fixture.go:253:34 flow_sort_moved__ref_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__ref_by) Swap(i, j int) {rt.P("fixture.go:257:34 flow_sort_moved__ref_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__ref_big() int {rt.P("fixture.go:261:6 flow_sort_moved__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:269:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_sort_moved__ref() {rt.P("fixture.go:273:6 flow_sort_moved__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__ref_big(), x}
	b := flow_sort_moved__ref_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

type ctrl_1__call_by []int

func (s ctrl_1__call_by) Len() int {rt.P("fixture.go:290:26 ctrl_1__call_by.Len")
	return len(s)
}

func (s ctrl_1__call_by) Less(i, j int) bool {rt.P("fixture.go:294:26 ctrl_1__call_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__call_by) Swap(i, j int) {rt.P("fixture.go:298:26 ctrl_1__call_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__call_big() int {rt.P("fixture.go:302:6 ctrl_1__call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:310:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__call_big(), x}
	b := ctrl_1__call_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:321:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_by []int

func (s ctrl_1__generic_by) Len() int {rt.P("fixture.go:328:29 ctrl_1__generic_by.Len")
	return len(s)
}

func (s ctrl_1__generic_by) Less(i, j int) bool {rt.P("fixture.go:332:29 ctrl_1__generic_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__generic_by) Swap(i, j int) {rt.P("fixture.go:336:29 ctrl_1__generic_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__generic_big() int {rt.P("fixture.go:340:6 ctrl_1__generic_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:348:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:353:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__generic_big(), x}
	b := ctrl_1__generic_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

type ctrl_1__closure_by []int

func (s ctrl_1__closure_by) Len() int {rt.P("fixture.go:367:29 ctrl_1__closure_by.Len")
	return len(s)
}

func (s ctrl_1__closure_by) Less(i, j int) bool {rt.P("fixture.go:371:29 ctrl_1__closure_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__closure_by) Swap(i, j int) {rt.P("fixture.go:375:29 ctrl_1__closure_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__closure_big() int {rt.P("fixture.go:379:6 ctrl_1__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:387:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:389:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := []int{ctrl_1__closure_big(), x}
		b := ctrl_1__closure_by(s)
		sort.Sort(b)
		r := s[0]
		sink(r)
	}
	ctxCl()
}

type ctrl_1__iface_by []int

func (s ctrl_1__iface_by) Len() int {rt.P("fixture.go:404:27 ctrl_1__iface_by.Len")
	return len(s)
}

func (s ctrl_1__iface_by) Less(i, j int) bool {rt.P("fixture.go:408:27 ctrl_1__iface_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__iface_by) Swap(i, j int) {rt.P("fixture.go:412:27 ctrl_1__iface_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__iface_big() int {rt.P("fixture.go:416:6 ctrl_1__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:428:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__iface_big(), x}
	b := ctrl_1__iface_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:439:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_by []int

func (s ctrl_1__field_by) Len() int {rt.P("fixture.go:447:27 ctrl_1__field_by.Len")
	return len(s)
}

func (s ctrl_1__field_by) Less(i, j int) bool {rt.P("fixture.go:451:27 ctrl_1__field_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__field_by) Swap(i, j int) {rt.P("fixture.go:455:27 ctrl_1__field_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__field_big() int {rt.P("fixture.go:459:6 ctrl_1__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:469:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__field_big(), x}
	b := ctrl_1__field_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

type ctrl_1__elem_by []int

func (s ctrl_1__elem_by) Len() int {rt.P("fixture.go:486:26 ctrl_1__elem_by.Len")
	return len(s)
}

func (s ctrl_1__elem_by) Less(i, j int) bool {rt.P("fixture.go:490:26 ctrl_1__elem_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__elem_by) Swap(i, j int) {rt.P("fixture.go:494:26 ctrl_1__elem_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__elem_big() int {rt.P("fixture.go:498:6 ctrl_1__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__elem() {rt.P("fixture.go:506:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__elem_big(), x}
	b := ctrl_1__elem_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

type ctrl_1__ref_by []int

func (s ctrl_1__ref_by) Len() int {rt.P("fixture.go:522:25 ctrl_1__ref_by.Len")
	return len(s)
}

func (s ctrl_1__ref_by) Less(i, j int) bool {rt.P("fixture.go:526:25 ctrl_1__ref_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__ref_by) Swap(i, j int) {rt.P("fixture.go:530:25 ctrl_1__ref_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__ref_big() int {rt.P("fixture.go:534:6 ctrl_1__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:542:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:546:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__ref_big(), x}
	b := ctrl_1__ref_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_sort_moved__call": flow_sort_moved__call,
	"flow_sort_moved__generic": flow_sort_moved__generic,
	"flow_sort_moved__closure": flow_sort_moved__closure,
	"flow_sort_moved__iface": flow_sort_moved__iface,
	"flow_sort_moved__field": flow_sort_moved__field,
	"flow_sort_moved__elem": flow_sort_moved__elem,
	"flow_sort_moved__ref": flow_sort_moved__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
