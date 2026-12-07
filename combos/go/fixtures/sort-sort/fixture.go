package main

import (
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/sort-sort/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:38:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__call_big(), x}
	b := flow_sort_moved__call_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func flow_sort_moved__call() {rt.P("fixture.go:49:6 flow_sort_moved__call")
	ctxS := source()
	ctxCallE(ctxS)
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
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:81:6 ctxGenE")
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

type flow_sort_moved__file_by []int

func (s flow_sort_moved__file_by) Len() int {rt.P("fixture.go:95:35 flow_sort_moved__file_by.Len")
	return len(s)
}

func (s flow_sort_moved__file_by) Less(i, j int) bool {rt.P("fixture.go:99:35 flow_sort_moved__file_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__file_by) Swap(i, j int) {rt.P("fixture.go:103:35 flow_sort_moved__file_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__file_big() int {rt.P("fixture.go:107:6 flow_sort_moved__file_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sort_moved__file() {rt.P("fixture.go:115:6 flow_sort_moved__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_sort_moved__pkg() {rt.P("fixture.go:120:6 flow_sort_moved__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flow_sort_moved__closure_by []int

func (s flow_sort_moved__closure_by) Len() int {rt.P("fixture.go:127:38 flow_sort_moved__closure_by.Len")
	return len(s)
}

func (s flow_sort_moved__closure_by) Less(i, j int) bool {rt.P("fixture.go:131:38 flow_sort_moved__closure_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__closure_by) Swap(i, j int) {rt.P("fixture.go:135:38 flow_sort_moved__closure_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__closure_big() int {rt.P("fixture.go:139:6 flow_sort_moved__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sort_moved__closure() {rt.P("fixture.go:147:6 flow_sort_moved__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:149:11 func-lit")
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

func (s flow_sort_moved__iface_by) Len() int {rt.P("fixture.go:164:36 flow_sort_moved__iface_by.Len")
	return len(s)
}

func (s flow_sort_moved__iface_by) Less(i, j int) bool {rt.P("fixture.go:168:36 flow_sort_moved__iface_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__iface_by) Swap(i, j int) {rt.P("fixture.go:172:36 flow_sort_moved__iface_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__iface_big() int {rt.P("fixture.go:176:6 flow_sort_moved__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:188:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__iface_big(), x}
	b := flow_sort_moved__iface_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func flow_sort_moved__iface() {rt.P("fixture.go:199:6 flow_sort_moved__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_sort_moved__field_by []int

func (s flow_sort_moved__field_by) Len() int {rt.P("fixture.go:207:36 flow_sort_moved__field_by.Len")
	return len(s)
}

func (s flow_sort_moved__field_by) Less(i, j int) bool {rt.P("fixture.go:211:36 flow_sort_moved__field_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__field_by) Swap(i, j int) {rt.P("fixture.go:215:36 flow_sort_moved__field_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__field_big() int {rt.P("fixture.go:219:6 flow_sort_moved__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxE struct{ f int }

func flow_sort_moved__field() {rt.P("fixture.go:229:6 flow_sort_moved__field")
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

func (s flow_sort_moved__elem_by) Len() int {rt.P("fixture.go:246:35 flow_sort_moved__elem_by.Len")
	return len(s)
}

func (s flow_sort_moved__elem_by) Less(i, j int) bool {rt.P("fixture.go:250:35 flow_sort_moved__elem_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__elem_by) Swap(i, j int) {rt.P("fixture.go:254:35 flow_sort_moved__elem_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__elem_big() int {rt.P("fixture.go:258:6 flow_sort_moved__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func flow_sort_moved__elem() {rt.P("fixture.go:266:6 flow_sort_moved__elem")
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

func (s flow_sort_moved__ref_by) Len() int {rt.P("fixture.go:282:34 flow_sort_moved__ref_by.Len")
	return len(s)
}

func (s flow_sort_moved__ref_by) Less(i, j int) bool {rt.P("fixture.go:286:34 flow_sort_moved__ref_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__ref_by) Swap(i, j int) {rt.P("fixture.go:290:34 flow_sort_moved__ref_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__ref_big() int {rt.P("fixture.go:294:6 flow_sort_moved__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:302:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_sort_moved__ref() {rt.P("fixture.go:306:6 flow_sort_moved__ref")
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

func (s ctrl_1__call_by) Len() int {rt.P("fixture.go:323:26 ctrl_1__call_by.Len")
	return len(s)
}

func (s ctrl_1__call_by) Less(i, j int) bool {rt.P("fixture.go:327:26 ctrl_1__call_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__call_by) Swap(i, j int) {rt.P("fixture.go:331:26 ctrl_1__call_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__call_big() int {rt.P("fixture.go:335:6 ctrl_1__call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:343:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__call_big(), x}
	b := ctrl_1__call_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:354:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_by []int

func (s ctrl_1__generic_by) Len() int {rt.P("fixture.go:361:29 ctrl_1__generic_by.Len")
	return len(s)
}

func (s ctrl_1__generic_by) Less(i, j int) bool {rt.P("fixture.go:365:29 ctrl_1__generic_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__generic_by) Swap(i, j int) {rt.P("fixture.go:369:29 ctrl_1__generic_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__generic_big() int {rt.P("fixture.go:373:6 ctrl_1__generic_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:381:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:386:6 ctxGenC")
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

type ctrl_1__file_by []int

func (s ctrl_1__file_by) Len() int {rt.P("fixture.go:400:26 ctrl_1__file_by.Len")
	return len(s)
}

func (s ctrl_1__file_by) Less(i, j int) bool {rt.P("fixture.go:404:26 ctrl_1__file_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__file_by) Swap(i, j int) {rt.P("fixture.go:408:26 ctrl_1__file_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__file_big() int {rt.P("fixture.go:412:6 ctrl_1__file_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__file() {rt.P("fixture.go:420:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:425:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type ctrl_1__closure_by []int

func (s ctrl_1__closure_by) Len() int {rt.P("fixture.go:432:29 ctrl_1__closure_by.Len")
	return len(s)
}

func (s ctrl_1__closure_by) Less(i, j int) bool {rt.P("fixture.go:436:29 ctrl_1__closure_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__closure_by) Swap(i, j int) {rt.P("fixture.go:440:29 ctrl_1__closure_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__closure_big() int {rt.P("fixture.go:444:6 ctrl_1__closure_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:452:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:454:11 func-lit")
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

func (s ctrl_1__iface_by) Len() int {rt.P("fixture.go:469:27 ctrl_1__iface_by.Len")
	return len(s)
}

func (s ctrl_1__iface_by) Less(i, j int) bool {rt.P("fixture.go:473:27 ctrl_1__iface_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__iface_by) Swap(i, j int) {rt.P("fixture.go:477:27 ctrl_1__iface_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__iface_big() int {rt.P("fixture.go:481:6 ctrl_1__iface_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:493:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__iface_big(), x}
	b := ctrl_1__iface_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:504:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_by []int

func (s ctrl_1__field_by) Len() int {rt.P("fixture.go:512:27 ctrl_1__field_by.Len")
	return len(s)
}

func (s ctrl_1__field_by) Less(i, j int) bool {rt.P("fixture.go:516:27 ctrl_1__field_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__field_by) Swap(i, j int) {rt.P("fixture.go:520:27 ctrl_1__field_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__field_big() int {rt.P("fixture.go:524:6 ctrl_1__field_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:534:6 ctrl_1__field")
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

func (s ctrl_1__elem_by) Len() int {rt.P("fixture.go:551:26 ctrl_1__elem_by.Len")
	return len(s)
}

func (s ctrl_1__elem_by) Less(i, j int) bool {rt.P("fixture.go:555:26 ctrl_1__elem_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__elem_by) Swap(i, j int) {rt.P("fixture.go:559:26 ctrl_1__elem_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__elem_big() int {rt.P("fixture.go:563:6 ctrl_1__elem_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctrl_1__elem() {rt.P("fixture.go:571:6 ctrl_1__elem")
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

func (s ctrl_1__ref_by) Len() int {rt.P("fixture.go:587:25 ctrl_1__ref_by.Len")
	return len(s)
}

func (s ctrl_1__ref_by) Less(i, j int) bool {rt.P("fixture.go:591:25 ctrl_1__ref_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__ref_by) Swap(i, j int) {rt.P("fixture.go:595:25 ctrl_1__ref_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__ref_big() int {rt.P("fixture.go:599:6 ctrl_1__ref_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:607:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:611:6 ctrl_1__ref")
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
