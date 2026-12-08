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

type flow_sort_moved_string__call_by []string

func (s flow_sort_moved_string__call_by) Len() int {rt.P("fixture.go:628:42 flow_sort_moved_string__call_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__call_by) Less(i, j int) bool {rt.P("fixture.go:632:42 flow_sort_moved_string__call_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__call_by) Swap(i, j int) {rt.P("fixture.go:636:42 flow_sort_moved_string__call_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__call_big() string {rt.P("fixture.go:640:6 flow_sort_moved_string__call_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:648:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string__call_big(), x}
	b := flow_sort_moved_string__call_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

func flow_sort_moved_string__call() {rt.P("fixture.go:659:6 flow_sort_moved_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

type flow_sort_moved_string__generic_by []string

func (s flow_sort_moved_string__generic_by) Len() int {rt.P("fixture.go:666:45 flow_sort_moved_string__generic_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__generic_by) Less(i, j int) bool {rt.P("fixture.go:670:45 flow_sort_moved_string__generic_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__generic_by) Swap(i, j int) {rt.P("fixture.go:674:45 flow_sort_moved_string__generic_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__generic_big() string {rt.P("fixture.go:678:6 flow_sort_moved_string__generic_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func flow_sort_moved_string__generic() {rt.P("fixture.go:686:6 flow_sort_moved_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:691:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string__generic_big(), x}
	b := flow_sort_moved_string__generic_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

type flow_sort_moved_string__file_by []string

func (s flow_sort_moved_string__file_by) Len() int {rt.P("fixture.go:705:42 flow_sort_moved_string__file_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__file_by) Less(i, j int) bool {rt.P("fixture.go:709:42 flow_sort_moved_string__file_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__file_by) Swap(i, j int) {rt.P("fixture.go:713:42 flow_sort_moved_string__file_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__file_big() string {rt.P("fixture.go:717:6 flow_sort_moved_string__file_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func flow_sort_moved_string__file() {rt.P("fixture.go:725:6 flow_sort_moved_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_sort_moved_string__pkg() {rt.P("fixture.go:730:6 flow_sort_moved_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

type flow_sort_moved_string__closure_by []string

func (s flow_sort_moved_string__closure_by) Len() int {rt.P("fixture.go:737:45 flow_sort_moved_string__closure_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__closure_by) Less(i, j int) bool {rt.P("fixture.go:741:45 flow_sort_moved_string__closure_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__closure_by) Swap(i, j int) {rt.P("fixture.go:745:45 flow_sort_moved_string__closure_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__closure_big() string {rt.P("fixture.go:749:6 flow_sort_moved_string__closure_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func flow_sort_moved_string__closure() {rt.P("fixture.go:757:6 flow_sort_moved_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:759:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		s := []string{flow_sort_moved_string__closure_big(), x}
		b := flow_sort_moved_string__closure_by(s)
		sort.Sort(b)
		r := s[0]
		sinkString(r)
	}
	ctxCl()
}

type flow_sort_moved_string__iface_by []string

func (s flow_sort_moved_string__iface_by) Len() int {rt.P("fixture.go:774:43 flow_sort_moved_string__iface_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__iface_by) Less(i, j int) bool {rt.P("fixture.go:778:43 flow_sort_moved_string__iface_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__iface_by) Swap(i, j int) {rt.P("fixture.go:782:43 flow_sort_moved_string__iface_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__iface_big() string {rt.P("fixture.go:786:6 flow_sort_moved_string__iface_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:798:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string__iface_big(), x}
	b := flow_sort_moved_string__iface_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

func flow_sort_moved_string__iface() {rt.P("fixture.go:809:6 flow_sort_moved_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type flow_sort_moved_string__field_by []string

func (s flow_sort_moved_string__field_by) Len() int {rt.P("fixture.go:817:43 flow_sort_moved_string__field_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__field_by) Less(i, j int) bool {rt.P("fixture.go:821:43 flow_sort_moved_string__field_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__field_by) Swap(i, j int) {rt.P("fixture.go:825:43 flow_sort_moved_string__field_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__field_big() string {rt.P("fixture.go:829:6 flow_sort_moved_string__field_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxBoxSE struct{ f string }

func flow_sort_moved_string__field() {rt.P("fixture.go:839:6 flow_sort_moved_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string__field_big(), x}
	b := flow_sort_moved_string__field_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

type flow_sort_moved_string__elem_by []string

func (s flow_sort_moved_string__elem_by) Len() int {rt.P("fixture.go:856:42 flow_sort_moved_string__elem_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__elem_by) Less(i, j int) bool {rt.P("fixture.go:860:42 flow_sort_moved_string__elem_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__elem_by) Swap(i, j int) {rt.P("fixture.go:864:42 flow_sort_moved_string__elem_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__elem_big() string {rt.P("fixture.go:868:6 flow_sort_moved_string__elem_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func flow_sort_moved_string__elem() {rt.P("fixture.go:876:6 flow_sort_moved_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string__elem_big(), x}
	b := flow_sort_moved_string__elem_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

type flow_sort_moved_string__ref_by []string

func (s flow_sort_moved_string__ref_by) Len() int {rt.P("fixture.go:892:41 flow_sort_moved_string__ref_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__ref_by) Less(i, j int) bool {rt.P("fixture.go:896:41 flow_sort_moved_string__ref_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__ref_by) Swap(i, j int) {rt.P("fixture.go:900:41 flow_sort_moved_string__ref_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__ref_big() string {rt.P("fixture.go:904:6 flow_sort_moved_string__ref_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:912:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_sort_moved_string__ref() {rt.P("fixture.go:916:6 flow_sort_moved_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string__ref_big(), x}
	b := flow_sort_moved_string__ref_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

type ctrl_2__call_by []string

func (s ctrl_2__call_by) Len() int {rt.P("fixture.go:933:26 ctrl_2__call_by.Len")
	return len(s)
}

func (s ctrl_2__call_by) Less(i, j int) bool {rt.P("fixture.go:937:26 ctrl_2__call_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2__call_by) Swap(i, j int) {rt.P("fixture.go:941:26 ctrl_2__call_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2__call_big() string {rt.P("fixture.go:945:6 ctrl_2__call_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:953:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__call_big(), x}
	b := ctrl_2__call_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:964:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

type ctrl_2__generic_by []string

func (s ctrl_2__generic_by) Len() int {rt.P("fixture.go:971:29 ctrl_2__generic_by.Len")
	return len(s)
}

func (s ctrl_2__generic_by) Less(i, j int) bool {rt.P("fixture.go:975:29 ctrl_2__generic_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2__generic_by) Swap(i, j int) {rt.P("fixture.go:979:29 ctrl_2__generic_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2__generic_big() string {rt.P("fixture.go:983:6 ctrl_2__generic_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctrl_2__generic() {rt.P("fixture.go:991:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:996:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__generic_big(), x}
	b := ctrl_2__generic_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

type ctrl_2__file_by []string

func (s ctrl_2__file_by) Len() int {rt.P("fixture.go:1010:26 ctrl_2__file_by.Len")
	return len(s)
}

func (s ctrl_2__file_by) Less(i, j int) bool {rt.P("fixture.go:1014:26 ctrl_2__file_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2__file_by) Swap(i, j int) {rt.P("fixture.go:1018:26 ctrl_2__file_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2__file_big() string {rt.P("fixture.go:1022:6 ctrl_2__file_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctrl_2__file() {rt.P("fixture.go:1030:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:1035:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

type ctrl_2__closure_by []string

func (s ctrl_2__closure_by) Len() int {rt.P("fixture.go:1042:29 ctrl_2__closure_by.Len")
	return len(s)
}

func (s ctrl_2__closure_by) Less(i, j int) bool {rt.P("fixture.go:1046:29 ctrl_2__closure_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2__closure_by) Swap(i, j int) {rt.P("fixture.go:1050:29 ctrl_2__closure_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2__closure_big() string {rt.P("fixture.go:1054:6 ctrl_2__closure_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctrl_2__closure() {rt.P("fixture.go:1062:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:1064:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		s := []string{ctrl_2__closure_big(), x}
		b := ctrl_2__closure_by(s)
		sort.Sort(b)
		r := s[0]
		sinkString(r)
	}
	ctxCl()
}

type ctrl_2__iface_by []string

func (s ctrl_2__iface_by) Len() int {rt.P("fixture.go:1079:27 ctrl_2__iface_by.Len")
	return len(s)
}

func (s ctrl_2__iface_by) Less(i, j int) bool {rt.P("fixture.go:1083:27 ctrl_2__iface_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2__iface_by) Swap(i, j int) {rt.P("fixture.go:1087:27 ctrl_2__iface_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2__iface_big() string {rt.P("fixture.go:1091:6 ctrl_2__iface_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:1103:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__iface_big(), x}
	b := ctrl_2__iface_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:1114:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctrl_2__field_by []string

func (s ctrl_2__field_by) Len() int {rt.P("fixture.go:1122:27 ctrl_2__field_by.Len")
	return len(s)
}

func (s ctrl_2__field_by) Less(i, j int) bool {rt.P("fixture.go:1126:27 ctrl_2__field_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2__field_by) Swap(i, j int) {rt.P("fixture.go:1130:27 ctrl_2__field_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2__field_big() string {rt.P("fixture.go:1134:6 ctrl_2__field_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:1144:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__field_big(), x}
	b := ctrl_2__field_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

type ctrl_2__elem_by []string

func (s ctrl_2__elem_by) Len() int {rt.P("fixture.go:1161:26 ctrl_2__elem_by.Len")
	return len(s)
}

func (s ctrl_2__elem_by) Less(i, j int) bool {rt.P("fixture.go:1165:26 ctrl_2__elem_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2__elem_by) Swap(i, j int) {rt.P("fixture.go:1169:26 ctrl_2__elem_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2__elem_big() string {rt.P("fixture.go:1173:6 ctrl_2__elem_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctrl_2__elem() {rt.P("fixture.go:1181:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__elem_big(), x}
	b := ctrl_2__elem_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

type ctrl_2__ref_by []string

func (s ctrl_2__ref_by) Len() int {rt.P("fixture.go:1197:25 ctrl_2__ref_by.Len")
	return len(s)
}

func (s ctrl_2__ref_by) Less(i, j int) bool {rt.P("fixture.go:1201:25 ctrl_2__ref_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2__ref_by) Swap(i, j int) {rt.P("fixture.go:1205:25 ctrl_2__ref_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2__ref_big() string {rt.P("fixture.go:1209:6 ctrl_2__ref_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:1217:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:1221:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__ref_big(), x}
	b := ctrl_2__ref_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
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
	"flow_sort_moved_string__call": flow_sort_moved_string__call,
	"flow_sort_moved_string__generic": flow_sort_moved_string__generic,
	"flow_sort_moved_string__file": flow_sort_moved_string__file,
	"flow_sort_moved_string__pkg": flow_sort_moved_string__pkg,
	"flow_sort_moved_string__closure": flow_sort_moved_string__closure,
	"flow_sort_moved_string__iface": flow_sort_moved_string__iface,
	"flow_sort_moved_string__field": flow_sort_moved_string__field,
	"flow_sort_moved_string__elem": flow_sort_moved_string__elem,
	"flow_sort_moved_string__ref": flow_sort_moved_string__ref,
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
