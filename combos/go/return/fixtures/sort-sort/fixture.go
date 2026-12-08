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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:37:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__call_big(), x}
	b := flow_sort_moved__call_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

func flow_sort_moved__call() {rt.P("fixture.go:48:6 flow_sort_moved__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flow_sort_moved__generic_by []int

func (s flow_sort_moved__generic_by) Len() int {rt.P("fixture.go:56:38 flow_sort_moved__generic_by.Len")
	return len(s)
}

func (s flow_sort_moved__generic_by) Less(i, j int) bool {rt.P("fixture.go:60:38 flow_sort_moved__generic_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__generic_by) Swap(i, j int) {rt.P("fixture.go:64:38 flow_sort_moved__generic_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__generic_big() int {rt.P("fixture.go:68:6 flow_sort_moved__generic_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sort_moved__generic() {rt.P("fixture.go:76:6 flow_sort_moved__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:82:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__generic_big(), x}
	b := flow_sort_moved__generic_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

type flow_sort_moved__closure_by []int

func (s flow_sort_moved__closure_by) Len() int {rt.P("fixture.go:96:38 flow_sort_moved__closure_by.Len")
	return len(s)
}

func (s flow_sort_moved__closure_by) Less(i, j int) bool {rt.P("fixture.go:100:38 flow_sort_moved__closure_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__closure_by) Swap(i, j int) {rt.P("fixture.go:104:38 flow_sort_moved__closure_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__closure_big() int {rt.P("fixture.go:108:6 flow_sort_moved__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sort_moved__closure() {rt.P("fixture.go:116:6 flow_sort_moved__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:118:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := []int{flow_sort_moved__closure_big(), x}
		b := flow_sort_moved__closure_by(s)
		sort.Sort(b)
		r := s[0]
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flow_sort_moved__iface_by []int

func (s flow_sort_moved__iface_by) Len() int {rt.P("fixture.go:134:36 flow_sort_moved__iface_by.Len")
	return len(s)
}

func (s flow_sort_moved__iface_by) Less(i, j int) bool {rt.P("fixture.go:138:36 flow_sort_moved__iface_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__iface_by) Swap(i, j int) {rt.P("fixture.go:142:36 flow_sort_moved__iface_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__iface_big() int {rt.P("fixture.go:146:6 flow_sort_moved__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:158:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__iface_big(), x}
	b := flow_sort_moved__iface_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

func flow_sort_moved__iface() {rt.P("fixture.go:169:6 flow_sort_moved__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_sort_moved__field_by []int

func (s flow_sort_moved__field_by) Len() int {rt.P("fixture.go:178:36 flow_sort_moved__field_by.Len")
	return len(s)
}

func (s flow_sort_moved__field_by) Less(i, j int) bool {rt.P("fixture.go:182:36 flow_sort_moved__field_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__field_by) Swap(i, j int) {rt.P("fixture.go:186:36 flow_sort_moved__field_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__field_big() int {rt.P("fixture.go:190:6 flow_sort_moved__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:200:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__field_big(), x}
	b := flow_sort_moved__field_by(s)
	sort.Sort(b)
	r := s[0]
	ctxB.f = r
}

func flow_sort_moved__field() {rt.P("fixture.go:211:6 flow_sort_moved__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_sort_moved__elem_by []int

func (s flow_sort_moved__elem_by) Len() int {rt.P("fixture.go:221:35 flow_sort_moved__elem_by.Len")
	return len(s)
}

func (s flow_sort_moved__elem_by) Less(i, j int) bool {rt.P("fixture.go:225:35 flow_sort_moved__elem_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__elem_by) Swap(i, j int) {rt.P("fixture.go:229:35 flow_sort_moved__elem_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__elem_big() int {rt.P("fixture.go:233:6 flow_sort_moved__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:241:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__elem_big(), x}
	b := flow_sort_moved__elem_by(s)
	sort.Sort(b)
	r := s[0]
	return []int{r}
}

func flow_sort_moved__elem() {rt.P("fixture.go:252:6 flow_sort_moved__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_sort_moved__ref_by []int

func (s flow_sort_moved__ref_by) Len() int {rt.P("fixture.go:261:34 flow_sort_moved__ref_by.Len")
	return len(s)
}

func (s flow_sort_moved__ref_by) Less(i, j int) bool {rt.P("fixture.go:265:34 flow_sort_moved__ref_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__ref_by) Swap(i, j int) {rt.P("fixture.go:269:34 flow_sort_moved__ref_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__ref_big() int {rt.P("fixture.go:273:6 flow_sort_moved__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:281:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__ref_big(), x}
	b := flow_sort_moved__ref_by(s)
	sort.Sort(b)
	r := s[0]
	*ctxO = r
}

func flow_sort_moved__ref() {rt.P("fixture.go:292:6 flow_sort_moved__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_by []int

func (s ctrl_1__call_by) Len() int {rt.P("fixture.go:302:26 ctrl_1__call_by.Len")
	return len(s)
}

func (s ctrl_1__call_by) Less(i, j int) bool {rt.P("fixture.go:306:26 ctrl_1__call_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__call_by) Swap(i, j int) {rt.P("fixture.go:310:26 ctrl_1__call_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__call_big() int {rt.P("fixture.go:314:6 ctrl_1__call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:322:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__call_big(), x}
	b := ctrl_1__call_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

func ctrl_1__call() {rt.P("fixture.go:333:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_by []int

func (s ctrl_1__generic_by) Len() int {rt.P("fixture.go:341:29 ctrl_1__generic_by.Len")
	return len(s)
}

func (s ctrl_1__generic_by) Less(i, j int) bool {rt.P("fixture.go:345:29 ctrl_1__generic_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__generic_by) Swap(i, j int) {rt.P("fixture.go:349:29 ctrl_1__generic_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__generic_big() int {rt.P("fixture.go:353:6 ctrl_1__generic_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:361:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:367:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__generic_big(), x}
	b := ctrl_1__generic_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

type ctrl_1__closure_by []int

func (s ctrl_1__closure_by) Len() int {rt.P("fixture.go:381:29 ctrl_1__closure_by.Len")
	return len(s)
}

func (s ctrl_1__closure_by) Less(i, j int) bool {rt.P("fixture.go:385:29 ctrl_1__closure_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__closure_by) Swap(i, j int) {rt.P("fixture.go:389:29 ctrl_1__closure_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__closure_big() int {rt.P("fixture.go:393:6 ctrl_1__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:401:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:403:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := []int{ctrl_1__closure_big(), x}
		b := ctrl_1__closure_by(s)
		sort.Sort(b)
		r := s[0]
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctrl_1__iface_by []int

func (s ctrl_1__iface_by) Len() int {rt.P("fixture.go:419:27 ctrl_1__iface_by.Len")
	return len(s)
}

func (s ctrl_1__iface_by) Less(i, j int) bool {rt.P("fixture.go:423:27 ctrl_1__iface_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__iface_by) Swap(i, j int) {rt.P("fixture.go:427:27 ctrl_1__iface_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__iface_big() int {rt.P("fixture.go:431:6 ctrl_1__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:443:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__iface_big(), x}
	b := ctrl_1__iface_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:454:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_by []int

func (s ctrl_1__field_by) Len() int {rt.P("fixture.go:463:27 ctrl_1__field_by.Len")
	return len(s)
}

func (s ctrl_1__field_by) Less(i, j int) bool {rt.P("fixture.go:467:27 ctrl_1__field_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__field_by) Swap(i, j int) {rt.P("fixture.go:471:27 ctrl_1__field_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__field_big() int {rt.P("fixture.go:475:6 ctrl_1__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:485:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__field_big(), x}
	b := ctrl_1__field_by(s)
	sort.Sort(b)
	r := s[0]
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:496:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_by []int

func (s ctrl_1__elem_by) Len() int {rt.P("fixture.go:506:26 ctrl_1__elem_by.Len")
	return len(s)
}

func (s ctrl_1__elem_by) Less(i, j int) bool {rt.P("fixture.go:510:26 ctrl_1__elem_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__elem_by) Swap(i, j int) {rt.P("fixture.go:514:26 ctrl_1__elem_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__elem_big() int {rt.P("fixture.go:518:6 ctrl_1__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:526:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__elem_big(), x}
	b := ctrl_1__elem_by(s)
	sort.Sort(b)
	r := s[0]
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:537:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_by []int

func (s ctrl_1__ref_by) Len() int {rt.P("fixture.go:546:25 ctrl_1__ref_by.Len")
	return len(s)
}

func (s ctrl_1__ref_by) Less(i, j int) bool {rt.P("fixture.go:550:25 ctrl_1__ref_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__ref_by) Swap(i, j int) {rt.P("fixture.go:554:25 ctrl_1__ref_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__ref_big() int {rt.P("fixture.go:558:6 ctrl_1__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:566:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__ref_big(), x}
	b := ctrl_1__ref_by(s)
	sort.Sort(b)
	r := s[0]
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:577:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
