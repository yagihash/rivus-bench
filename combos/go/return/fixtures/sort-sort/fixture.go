package main

import (
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/sort-sort/carrier"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_sort_moved__call_by []int

func (s flow_sort_moved__call_by) Len() int {rt.P("fixture.go:18:35 flow_sort_moved__call_by.Len")
	return len(s)
}

func (s flow_sort_moved__call_by) Less(i, j int) bool {rt.P("fixture.go:22:35 flow_sort_moved__call_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__call_by) Swap(i, j int) {rt.P("fixture.go:26:35 flow_sort_moved__call_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__call_big() int {rt.P("fixture.go:30:6 flow_sort_moved__call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:38:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__call_big(), x}
	b := flow_sort_moved__call_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

func flow_sort_moved__call() {rt.P("fixture.go:49:6 flow_sort_moved__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flow_sort_moved__generic_by []int

func (s flow_sort_moved__generic_by) Len() int {rt.P("fixture.go:57:38 flow_sort_moved__generic_by.Len")
	return len(s)
}

func (s flow_sort_moved__generic_by) Less(i, j int) bool {rt.P("fixture.go:61:38 flow_sort_moved__generic_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__generic_by) Swap(i, j int) {rt.P("fixture.go:65:38 flow_sort_moved__generic_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__generic_big() int {rt.P("fixture.go:69:6 flow_sort_moved__generic_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sort_moved__generic() {rt.P("fixture.go:77:6 flow_sort_moved__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:83:6 ctxGenE")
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

type flow_sort_moved__file_by []int

func (s flow_sort_moved__file_by) Len() int {rt.P("fixture.go:97:35 flow_sort_moved__file_by.Len")
	return len(s)
}

func (s flow_sort_moved__file_by) Less(i, j int) bool {rt.P("fixture.go:101:35 flow_sort_moved__file_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__file_by) Swap(i, j int) {rt.P("fixture.go:105:35 flow_sort_moved__file_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__file_big() int {rt.P("fixture.go:109:6 flow_sort_moved__file_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sort_moved__file() {rt.P("fixture.go:117:6 flow_sort_moved__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_sort_moved__pkg() {rt.P("fixture.go:123:6 flow_sort_moved__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flow_sort_moved__closure_by []int

func (s flow_sort_moved__closure_by) Len() int {rt.P("fixture.go:131:38 flow_sort_moved__closure_by.Len")
	return len(s)
}

func (s flow_sort_moved__closure_by) Less(i, j int) bool {rt.P("fixture.go:135:38 flow_sort_moved__closure_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__closure_by) Swap(i, j int) {rt.P("fixture.go:139:38 flow_sort_moved__closure_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__closure_big() int {rt.P("fixture.go:143:6 flow_sort_moved__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sort_moved__closure() {rt.P("fixture.go:151:6 flow_sort_moved__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:153:11 func-lit")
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

func (s flow_sort_moved__iface_by) Len() int {rt.P("fixture.go:169:36 flow_sort_moved__iface_by.Len")
	return len(s)
}

func (s flow_sort_moved__iface_by) Less(i, j int) bool {rt.P("fixture.go:173:36 flow_sort_moved__iface_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__iface_by) Swap(i, j int) {rt.P("fixture.go:177:36 flow_sort_moved__iface_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__iface_big() int {rt.P("fixture.go:181:6 flow_sort_moved__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:193:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__iface_big(), x}
	b := flow_sort_moved__iface_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

func flow_sort_moved__iface() {rt.P("fixture.go:204:6 flow_sort_moved__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_sort_moved__field_by []int

func (s flow_sort_moved__field_by) Len() int {rt.P("fixture.go:213:36 flow_sort_moved__field_by.Len")
	return len(s)
}

func (s flow_sort_moved__field_by) Less(i, j int) bool {rt.P("fixture.go:217:36 flow_sort_moved__field_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__field_by) Swap(i, j int) {rt.P("fixture.go:221:36 flow_sort_moved__field_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__field_big() int {rt.P("fixture.go:225:6 flow_sort_moved__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:235:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__field_big(), x}
	b := flow_sort_moved__field_by(s)
	sort.Sort(b)
	r := s[0]
	ctxB.f = r
}

func flow_sort_moved__field() {rt.P("fixture.go:246:6 flow_sort_moved__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_sort_moved__elem_by []int

func (s flow_sort_moved__elem_by) Len() int {rt.P("fixture.go:256:35 flow_sort_moved__elem_by.Len")
	return len(s)
}

func (s flow_sort_moved__elem_by) Less(i, j int) bool {rt.P("fixture.go:260:35 flow_sort_moved__elem_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__elem_by) Swap(i, j int) {rt.P("fixture.go:264:35 flow_sort_moved__elem_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__elem_big() int {rt.P("fixture.go:268:6 flow_sort_moved__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:276:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__elem_big(), x}
	b := flow_sort_moved__elem_by(s)
	sort.Sort(b)
	r := s[0]
	return []int{r}
}

func flow_sort_moved__elem() {rt.P("fixture.go:287:6 flow_sort_moved__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_sort_moved__ref_by []int

func (s flow_sort_moved__ref_by) Len() int {rt.P("fixture.go:296:34 flow_sort_moved__ref_by.Len")
	return len(s)
}

func (s flow_sort_moved__ref_by) Less(i, j int) bool {rt.P("fixture.go:300:34 flow_sort_moved__ref_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__ref_by) Swap(i, j int) {rt.P("fixture.go:304:34 flow_sort_moved__ref_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__ref_big() int {rt.P("fixture.go:308:6 flow_sort_moved__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:316:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__ref_big(), x}
	b := flow_sort_moved__ref_by(s)
	sort.Sort(b)
	r := s[0]
	*ctxO = r
}

func flow_sort_moved__ref() {rt.P("fixture.go:327:6 flow_sort_moved__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_by []int

func (s ctrl_1__call_by) Len() int {rt.P("fixture.go:337:26 ctrl_1__call_by.Len")
	return len(s)
}

func (s ctrl_1__call_by) Less(i, j int) bool {rt.P("fixture.go:341:26 ctrl_1__call_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__call_by) Swap(i, j int) {rt.P("fixture.go:345:26 ctrl_1__call_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__call_big() int {rt.P("fixture.go:349:6 ctrl_1__call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:357:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__call_big(), x}
	b := ctrl_1__call_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

func ctrl_1__call() {rt.P("fixture.go:368:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_by []int

func (s ctrl_1__generic_by) Len() int {rt.P("fixture.go:376:29 ctrl_1__generic_by.Len")
	return len(s)
}

func (s ctrl_1__generic_by) Less(i, j int) bool {rt.P("fixture.go:380:29 ctrl_1__generic_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__generic_by) Swap(i, j int) {rt.P("fixture.go:384:29 ctrl_1__generic_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__generic_big() int {rt.P("fixture.go:388:6 ctrl_1__generic_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:396:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:402:6 ctxGenC")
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

type ctrl_1__file_by []int

func (s ctrl_1__file_by) Len() int {rt.P("fixture.go:416:26 ctrl_1__file_by.Len")
	return len(s)
}

func (s ctrl_1__file_by) Less(i, j int) bool {rt.P("fixture.go:420:26 ctrl_1__file_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__file_by) Swap(i, j int) {rt.P("fixture.go:424:26 ctrl_1__file_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__file_big() int {rt.P("fixture.go:428:6 ctrl_1__file_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__file() {rt.P("fixture.go:436:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:442:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type ctrl_1__closure_by []int

func (s ctrl_1__closure_by) Len() int {rt.P("fixture.go:450:29 ctrl_1__closure_by.Len")
	return len(s)
}

func (s ctrl_1__closure_by) Less(i, j int) bool {rt.P("fixture.go:454:29 ctrl_1__closure_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__closure_by) Swap(i, j int) {rt.P("fixture.go:458:29 ctrl_1__closure_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__closure_big() int {rt.P("fixture.go:462:6 ctrl_1__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:470:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:472:11 func-lit")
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

func (s ctrl_1__iface_by) Len() int {rt.P("fixture.go:488:27 ctrl_1__iface_by.Len")
	return len(s)
}

func (s ctrl_1__iface_by) Less(i, j int) bool {rt.P("fixture.go:492:27 ctrl_1__iface_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__iface_by) Swap(i, j int) {rt.P("fixture.go:496:27 ctrl_1__iface_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__iface_big() int {rt.P("fixture.go:500:6 ctrl_1__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:512:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__iface_big(), x}
	b := ctrl_1__iface_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:523:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_by []int

func (s ctrl_1__field_by) Len() int {rt.P("fixture.go:532:27 ctrl_1__field_by.Len")
	return len(s)
}

func (s ctrl_1__field_by) Less(i, j int) bool {rt.P("fixture.go:536:27 ctrl_1__field_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__field_by) Swap(i, j int) {rt.P("fixture.go:540:27 ctrl_1__field_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__field_big() int {rt.P("fixture.go:544:6 ctrl_1__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:554:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__field_big(), x}
	b := ctrl_1__field_by(s)
	sort.Sort(b)
	r := s[0]
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:565:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_by []int

func (s ctrl_1__elem_by) Len() int {rt.P("fixture.go:575:26 ctrl_1__elem_by.Len")
	return len(s)
}

func (s ctrl_1__elem_by) Less(i, j int) bool {rt.P("fixture.go:579:26 ctrl_1__elem_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__elem_by) Swap(i, j int) {rt.P("fixture.go:583:26 ctrl_1__elem_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__elem_big() int {rt.P("fixture.go:587:6 ctrl_1__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:595:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__elem_big(), x}
	b := ctrl_1__elem_by(s)
	sort.Sort(b)
	r := s[0]
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:606:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_by []int

func (s ctrl_1__ref_by) Len() int {rt.P("fixture.go:615:25 ctrl_1__ref_by.Len")
	return len(s)
}

func (s ctrl_1__ref_by) Less(i, j int) bool {rt.P("fixture.go:619:25 ctrl_1__ref_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__ref_by) Swap(i, j int) {rt.P("fixture.go:623:25 ctrl_1__ref_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__ref_big() int {rt.P("fixture.go:627:6 ctrl_1__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:635:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__ref_big(), x}
	b := ctrl_1__ref_by(s)
	sort.Sort(b)
	r := s[0]
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:646:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_sort_moved__call": flow_sort_moved__call,
	"flow_sort_moved__generic": flow_sort_moved__generic,
	"flow_sort_moved__file": flow_sort_moved__file,
	"flow_sort_moved__pkg": flow_sort_moved__pkg,
	"flow_sort_moved__closure": flow_sort_moved__closure,
	"flow_sort_moved__iface": flow_sort_moved__iface,
	"flow_sort_moved__field": flow_sort_moved__field,
	"flow_sort_moved__elem": flow_sort_moved__elem,
	"flow_sort_moved__ref": flow_sort_moved__ref,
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
