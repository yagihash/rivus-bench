package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/fmt-gostring/carrier"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_fmt_gostring_method__call_gs struct{ n int }

func (t flow_fmt_gostring_method__call_gs) GoString() string {rt.P("fixture.go:18:44 flow_fmt_gostring_method__call_gs.GoString")
	txt := flow_fmt_gostring_method__call_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__call_text(v int) string {rt.P("fixture.go:23:6 flow_fmt_gostring_method__call_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__call_view(s string) int {rt.P("fixture.go:27:6 flow_fmt_gostring_method__call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:36:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__call_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__call_view(s)
	sink(r)
}

func flow_fmt_gostring_method__call() {rt.P("fixture.go:46:6 flow_fmt_gostring_method__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flow_fmt_gostring_method__generic_gs struct{ n int }

func (t flow_fmt_gostring_method__generic_gs) GoString() string {rt.P("fixture.go:53:47 flow_fmt_gostring_method__generic_gs.GoString")
	txt := flow_fmt_gostring_method__generic_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__generic_text(v int) string {rt.P("fixture.go:58:6 flow_fmt_gostring_method__generic_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__generic_view(s string) int {rt.P("fixture.go:62:6 flow_fmt_gostring_method__generic_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_gostring_method__generic() {rt.P("fixture.go:71:6 flow_fmt_gostring_method__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:76:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__generic_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__generic_view(s)
	sink(r)
}

type flow_fmt_gostring_method__file_gs struct{ n int }

func (t flow_fmt_gostring_method__file_gs) GoString() string {rt.P("fixture.go:89:44 flow_fmt_gostring_method__file_gs.GoString")
	txt := flow_fmt_gostring_method__file_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__file_text(v int) string {rt.P("fixture.go:94:6 flow_fmt_gostring_method__file_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__file_view(s string) int {rt.P("fixture.go:98:6 flow_fmt_gostring_method__file_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_gostring_method__file() {rt.P("fixture.go:107:6 flow_fmt_gostring_method__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_fmt_gostring_method__pkg() {rt.P("fixture.go:112:6 flow_fmt_gostring_method__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flow_fmt_gostring_method__closure_gs struct{ n int }

func (t flow_fmt_gostring_method__closure_gs) GoString() string {rt.P("fixture.go:119:47 flow_fmt_gostring_method__closure_gs.GoString")
	txt := flow_fmt_gostring_method__closure_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__closure_text(v int) string {rt.P("fixture.go:124:6 flow_fmt_gostring_method__closure_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__closure_view(s string) int {rt.P("fixture.go:128:6 flow_fmt_gostring_method__closure_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_gostring_method__closure() {rt.P("fixture.go:137:6 flow_fmt_gostring_method__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:139:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		t := flow_fmt_gostring_method__closure_gs{n: x}
		s := fmt.Sprintf("%#v", t)
		r := flow_fmt_gostring_method__closure_view(s)
		sink(r)
	}
	ctxCl()
}

type flow_fmt_gostring_method__iface_gs struct{ n int }

func (t flow_fmt_gostring_method__iface_gs) GoString() string {rt.P("fixture.go:153:45 flow_fmt_gostring_method__iface_gs.GoString")
	txt := flow_fmt_gostring_method__iface_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__iface_text(v int) string {rt.P("fixture.go:158:6 flow_fmt_gostring_method__iface_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__iface_view(s string) int {rt.P("fixture.go:162:6 flow_fmt_gostring_method__iface_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:175:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__iface_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__iface_view(s)
	sink(r)
}

func flow_fmt_gostring_method__iface() {rt.P("fixture.go:185:6 flow_fmt_gostring_method__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_fmt_gostring_method__field_gs struct{ n int }

func (t flow_fmt_gostring_method__field_gs) GoString() string {rt.P("fixture.go:193:45 flow_fmt_gostring_method__field_gs.GoString")
	txt := flow_fmt_gostring_method__field_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__field_text(v int) string {rt.P("fixture.go:198:6 flow_fmt_gostring_method__field_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__field_view(s string) int {rt.P("fixture.go:202:6 flow_fmt_gostring_method__field_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxBoxE struct{ f int }

func flow_fmt_gostring_method__field() {rt.P("fixture.go:213:6 flow_fmt_gostring_method__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__field_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__field_view(s)
	sink(r)
}

type flow_fmt_gostring_method__elem_gs struct{ n int }

func (t flow_fmt_gostring_method__elem_gs) GoString() string {rt.P("fixture.go:229:44 flow_fmt_gostring_method__elem_gs.GoString")
	txt := flow_fmt_gostring_method__elem_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__elem_text(v int) string {rt.P("fixture.go:234:6 flow_fmt_gostring_method__elem_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__elem_view(s string) int {rt.P("fixture.go:238:6 flow_fmt_gostring_method__elem_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_gostring_method__elem() {rt.P("fixture.go:247:6 flow_fmt_gostring_method__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__elem_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__elem_view(s)
	sink(r)
}

type flow_fmt_gostring_method__ref_gs struct{ n int }

func (t flow_fmt_gostring_method__ref_gs) GoString() string {rt.P("fixture.go:262:43 flow_fmt_gostring_method__ref_gs.GoString")
	txt := flow_fmt_gostring_method__ref_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__ref_text(v int) string {rt.P("fixture.go:267:6 flow_fmt_gostring_method__ref_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__ref_view(s string) int {rt.P("fixture.go:271:6 flow_fmt_gostring_method__ref_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:280:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_fmt_gostring_method__ref() {rt.P("fixture.go:284:6 flow_fmt_gostring_method__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__ref_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__ref_view(s)
	sink(r)
}

type ctrl_1__call_gs struct{ n int }

func (t ctrl_1__call_gs) GoString() string {rt.P("fixture.go:300:26 ctrl_1__call_gs.GoString")
	txt := ctrl_1__call_text(t.n)
	return "g" + txt
}

func ctrl_1__call_text(v int) string {rt.P("fixture.go:305:6 ctrl_1__call_text")
	return fmt.Sprint(v)
}

func ctrl_1__call_view(s string) int {rt.P("fixture.go:309:6 ctrl_1__call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:318:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__call_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__call_view(s)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:328:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_gs struct{ n int }

func (t ctrl_1__generic_gs) GoString() string {rt.P("fixture.go:335:29 ctrl_1__generic_gs.GoString")
	txt := ctrl_1__generic_text(t.n)
	return "g" + txt
}

func ctrl_1__generic_text(v int) string {rt.P("fixture.go:340:6 ctrl_1__generic_text")
	return fmt.Sprint(v)
}

func ctrl_1__generic_view(s string) int {rt.P("fixture.go:344:6 ctrl_1__generic_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:353:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:358:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__generic_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__generic_view(s)
	sink(r)
}

type ctrl_1__file_gs struct{ n int }

func (t ctrl_1__file_gs) GoString() string {rt.P("fixture.go:371:26 ctrl_1__file_gs.GoString")
	txt := ctrl_1__file_text(t.n)
	return "g" + txt
}

func ctrl_1__file_text(v int) string {rt.P("fixture.go:376:6 ctrl_1__file_text")
	return fmt.Sprint(v)
}

func ctrl_1__file_view(s string) int {rt.P("fixture.go:380:6 ctrl_1__file_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__file() {rt.P("fixture.go:389:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:394:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type ctrl_1__closure_gs struct{ n int }

func (t ctrl_1__closure_gs) GoString() string {rt.P("fixture.go:401:29 ctrl_1__closure_gs.GoString")
	txt := ctrl_1__closure_text(t.n)
	return "g" + txt
}

func ctrl_1__closure_text(v int) string {rt.P("fixture.go:406:6 ctrl_1__closure_text")
	return fmt.Sprint(v)
}

func ctrl_1__closure_view(s string) int {rt.P("fixture.go:410:6 ctrl_1__closure_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:419:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:421:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		t := ctrl_1__closure_gs{n: x}
		s := fmt.Sprintf("%#v", t)
		r := ctrl_1__closure_view(s)
		sink(r)
	}
	ctxCl()
}

type ctrl_1__iface_gs struct{ n int }

func (t ctrl_1__iface_gs) GoString() string {rt.P("fixture.go:435:27 ctrl_1__iface_gs.GoString")
	txt := ctrl_1__iface_text(t.n)
	return "g" + txt
}

func ctrl_1__iface_text(v int) string {rt.P("fixture.go:440:6 ctrl_1__iface_text")
	return fmt.Sprint(v)
}

func ctrl_1__iface_view(s string) int {rt.P("fixture.go:444:6 ctrl_1__iface_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:457:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__iface_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__iface_view(s)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:467:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_gs struct{ n int }

func (t ctrl_1__field_gs) GoString() string {rt.P("fixture.go:475:27 ctrl_1__field_gs.GoString")
	txt := ctrl_1__field_text(t.n)
	return "g" + txt
}

func ctrl_1__field_text(v int) string {rt.P("fixture.go:480:6 ctrl_1__field_text")
	return fmt.Sprint(v)
}

func ctrl_1__field_view(s string) int {rt.P("fixture.go:484:6 ctrl_1__field_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:495:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__field_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__field_view(s)
	sink(r)
}

type ctrl_1__elem_gs struct{ n int }

func (t ctrl_1__elem_gs) GoString() string {rt.P("fixture.go:511:26 ctrl_1__elem_gs.GoString")
	txt := ctrl_1__elem_text(t.n)
	return "g" + txt
}

func ctrl_1__elem_text(v int) string {rt.P("fixture.go:516:6 ctrl_1__elem_text")
	return fmt.Sprint(v)
}

func ctrl_1__elem_view(s string) int {rt.P("fixture.go:520:6 ctrl_1__elem_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__elem() {rt.P("fixture.go:529:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__elem_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__elem_view(s)
	sink(r)
}

type ctrl_1__ref_gs struct{ n int }

func (t ctrl_1__ref_gs) GoString() string {rt.P("fixture.go:544:25 ctrl_1__ref_gs.GoString")
	txt := ctrl_1__ref_text(t.n)
	return "g" + txt
}

func ctrl_1__ref_text(v int) string {rt.P("fixture.go:549:6 ctrl_1__ref_text")
	return fmt.Sprint(v)
}

func ctrl_1__ref_view(s string) int {rt.P("fixture.go:553:6 ctrl_1__ref_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:562:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:566:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__ref_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__ref_view(s)
	sink(r)
}

type flow_fmt_gostring_method_string__call_gs struct{ n string }

func (t flow_fmt_gostring_method_string__call_gs) GoString() string {rt.P("fixture.go:582:51 flow_fmt_gostring_method_string__call_gs.GoString")
	txt := flow_fmt_gostring_method_string__call_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string__call_text(v string) string {rt.P("fixture.go:587:6 flow_fmt_gostring_method_string__call_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string__call_view(s string) string {rt.P("fixture.go:591:6 flow_fmt_gostring_method_string__call_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:600:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_gostring_method_string__call_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_string__call_view(s)
	sinkString(r)
}

func flow_fmt_gostring_method_string__call() {rt.P("fixture.go:610:6 flow_fmt_gostring_method_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

type flow_fmt_gostring_method_string__generic_gs struct{ n string }

func (t flow_fmt_gostring_method_string__generic_gs) GoString() string {rt.P("fixture.go:617:54 flow_fmt_gostring_method_string__generic_gs.GoString")
	txt := flow_fmt_gostring_method_string__generic_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string__generic_text(v string) string {rt.P("fixture.go:622:6 flow_fmt_gostring_method_string__generic_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string__generic_view(s string) string {rt.P("fixture.go:626:6 flow_fmt_gostring_method_string__generic_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func flow_fmt_gostring_method_string__generic() {rt.P("fixture.go:635:6 flow_fmt_gostring_method_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:640:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_gostring_method_string__generic_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_string__generic_view(s)
	sinkString(r)
}

type flow_fmt_gostring_method_string__file_gs struct{ n string }

func (t flow_fmt_gostring_method_string__file_gs) GoString() string {rt.P("fixture.go:653:51 flow_fmt_gostring_method_string__file_gs.GoString")
	txt := flow_fmt_gostring_method_string__file_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string__file_text(v string) string {rt.P("fixture.go:658:6 flow_fmt_gostring_method_string__file_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string__file_view(s string) string {rt.P("fixture.go:662:6 flow_fmt_gostring_method_string__file_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func flow_fmt_gostring_method_string__file() {rt.P("fixture.go:671:6 flow_fmt_gostring_method_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_fmt_gostring_method_string__pkg() {rt.P("fixture.go:676:6 flow_fmt_gostring_method_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

type flow_fmt_gostring_method_string__closure_gs struct{ n string }

func (t flow_fmt_gostring_method_string__closure_gs) GoString() string {rt.P("fixture.go:683:54 flow_fmt_gostring_method_string__closure_gs.GoString")
	txt := flow_fmt_gostring_method_string__closure_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string__closure_text(v string) string {rt.P("fixture.go:688:6 flow_fmt_gostring_method_string__closure_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string__closure_view(s string) string {rt.P("fixture.go:692:6 flow_fmt_gostring_method_string__closure_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func flow_fmt_gostring_method_string__closure() {rt.P("fixture.go:701:6 flow_fmt_gostring_method_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:703:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		t := flow_fmt_gostring_method_string__closure_gs{n: x}
		s := fmt.Sprintf("%#v", t)
		r := flow_fmt_gostring_method_string__closure_view(s)
		sinkString(r)
	}
	ctxCl()
}

type flow_fmt_gostring_method_string__iface_gs struct{ n string }

func (t flow_fmt_gostring_method_string__iface_gs) GoString() string {rt.P("fixture.go:717:52 flow_fmt_gostring_method_string__iface_gs.GoString")
	txt := flow_fmt_gostring_method_string__iface_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string__iface_text(v string) string {rt.P("fixture.go:722:6 flow_fmt_gostring_method_string__iface_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string__iface_view(s string) string {rt.P("fixture.go:726:6 flow_fmt_gostring_method_string__iface_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:739:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_gostring_method_string__iface_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_string__iface_view(s)
	sinkString(r)
}

func flow_fmt_gostring_method_string__iface() {rt.P("fixture.go:749:6 flow_fmt_gostring_method_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type flow_fmt_gostring_method_string__field_gs struct{ n string }

func (t flow_fmt_gostring_method_string__field_gs) GoString() string {rt.P("fixture.go:757:52 flow_fmt_gostring_method_string__field_gs.GoString")
	txt := flow_fmt_gostring_method_string__field_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string__field_text(v string) string {rt.P("fixture.go:762:6 flow_fmt_gostring_method_string__field_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string__field_view(s string) string {rt.P("fixture.go:766:6 flow_fmt_gostring_method_string__field_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

type ctxBoxSE struct{ f string }

func flow_fmt_gostring_method_string__field() {rt.P("fixture.go:777:6 flow_fmt_gostring_method_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_gostring_method_string__field_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_string__field_view(s)
	sinkString(r)
}

type flow_fmt_gostring_method_string__elem_gs struct{ n string }

func (t flow_fmt_gostring_method_string__elem_gs) GoString() string {rt.P("fixture.go:793:51 flow_fmt_gostring_method_string__elem_gs.GoString")
	txt := flow_fmt_gostring_method_string__elem_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string__elem_text(v string) string {rt.P("fixture.go:798:6 flow_fmt_gostring_method_string__elem_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string__elem_view(s string) string {rt.P("fixture.go:802:6 flow_fmt_gostring_method_string__elem_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func flow_fmt_gostring_method_string__elem() {rt.P("fixture.go:811:6 flow_fmt_gostring_method_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_gostring_method_string__elem_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_string__elem_view(s)
	sinkString(r)
}

type flow_fmt_gostring_method_string__ref_gs struct{ n string }

func (t flow_fmt_gostring_method_string__ref_gs) GoString() string {rt.P("fixture.go:826:50 flow_fmt_gostring_method_string__ref_gs.GoString")
	txt := flow_fmt_gostring_method_string__ref_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string__ref_text(v string) string {rt.P("fixture.go:831:6 flow_fmt_gostring_method_string__ref_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string__ref_view(s string) string {rt.P("fixture.go:835:6 flow_fmt_gostring_method_string__ref_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:844:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_fmt_gostring_method_string__ref() {rt.P("fixture.go:848:6 flow_fmt_gostring_method_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_gostring_method_string__ref_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_string__ref_view(s)
	sinkString(r)
}

type ctrl_2__call_gs struct{ n string }

func (t ctrl_2__call_gs) GoString() string {rt.P("fixture.go:864:26 ctrl_2__call_gs.GoString")
	txt := ctrl_2__call_text(t.n)
	return "g" + txt
}

func ctrl_2__call_text(v string) string {rt.P("fixture.go:869:6 ctrl_2__call_text")
	return fmt.Sprint(v)
}

func ctrl_2__call_view(s string) string {rt.P("fixture.go:873:6 ctrl_2__call_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:882:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__call_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_2__call_view(s)
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:892:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

type ctrl_2__generic_gs struct{ n string }

func (t ctrl_2__generic_gs) GoString() string {rt.P("fixture.go:899:29 ctrl_2__generic_gs.GoString")
	txt := ctrl_2__generic_text(t.n)
	return "g" + txt
}

func ctrl_2__generic_text(v string) string {rt.P("fixture.go:904:6 ctrl_2__generic_text")
	return fmt.Sprint(v)
}

func ctrl_2__generic_view(s string) string {rt.P("fixture.go:908:6 ctrl_2__generic_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctrl_2__generic() {rt.P("fixture.go:917:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:922:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__generic_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_2__generic_view(s)
	sinkString(r)
}

type ctrl_2__file_gs struct{ n string }

func (t ctrl_2__file_gs) GoString() string {rt.P("fixture.go:935:26 ctrl_2__file_gs.GoString")
	txt := ctrl_2__file_text(t.n)
	return "g" + txt
}

func ctrl_2__file_text(v string) string {rt.P("fixture.go:940:6 ctrl_2__file_text")
	return fmt.Sprint(v)
}

func ctrl_2__file_view(s string) string {rt.P("fixture.go:944:6 ctrl_2__file_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctrl_2__file() {rt.P("fixture.go:953:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:958:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

type ctrl_2__closure_gs struct{ n string }

func (t ctrl_2__closure_gs) GoString() string {rt.P("fixture.go:965:29 ctrl_2__closure_gs.GoString")
	txt := ctrl_2__closure_text(t.n)
	return "g" + txt
}

func ctrl_2__closure_text(v string) string {rt.P("fixture.go:970:6 ctrl_2__closure_text")
	return fmt.Sprint(v)
}

func ctrl_2__closure_view(s string) string {rt.P("fixture.go:974:6 ctrl_2__closure_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctrl_2__closure() {rt.P("fixture.go:983:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:985:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		t := ctrl_2__closure_gs{n: x}
		s := fmt.Sprintf("%#v", t)
		r := ctrl_2__closure_view(s)
		sinkString(r)
	}
	ctxCl()
}

type ctrl_2__iface_gs struct{ n string }

func (t ctrl_2__iface_gs) GoString() string {rt.P("fixture.go:999:27 ctrl_2__iface_gs.GoString")
	txt := ctrl_2__iface_text(t.n)
	return "g" + txt
}

func ctrl_2__iface_text(v string) string {rt.P("fixture.go:1004:6 ctrl_2__iface_text")
	return fmt.Sprint(v)
}

func ctrl_2__iface_view(s string) string {rt.P("fixture.go:1008:6 ctrl_2__iface_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:1021:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__iface_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_2__iface_view(s)
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:1031:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctrl_2__field_gs struct{ n string }

func (t ctrl_2__field_gs) GoString() string {rt.P("fixture.go:1039:27 ctrl_2__field_gs.GoString")
	txt := ctrl_2__field_text(t.n)
	return "g" + txt
}

func ctrl_2__field_text(v string) string {rt.P("fixture.go:1044:6 ctrl_2__field_text")
	return fmt.Sprint(v)
}

func ctrl_2__field_view(s string) string {rt.P("fixture.go:1048:6 ctrl_2__field_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:1059:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__field_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_2__field_view(s)
	sinkString(r)
}

type ctrl_2__elem_gs struct{ n string }

func (t ctrl_2__elem_gs) GoString() string {rt.P("fixture.go:1075:26 ctrl_2__elem_gs.GoString")
	txt := ctrl_2__elem_text(t.n)
	return "g" + txt
}

func ctrl_2__elem_text(v string) string {rt.P("fixture.go:1080:6 ctrl_2__elem_text")
	return fmt.Sprint(v)
}

func ctrl_2__elem_view(s string) string {rt.P("fixture.go:1084:6 ctrl_2__elem_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctrl_2__elem() {rt.P("fixture.go:1093:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__elem_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_2__elem_view(s)
	sinkString(r)
}

type ctrl_2__ref_gs struct{ n string }

func (t ctrl_2__ref_gs) GoString() string {rt.P("fixture.go:1108:25 ctrl_2__ref_gs.GoString")
	txt := ctrl_2__ref_text(t.n)
	return "g" + txt
}

func ctrl_2__ref_text(v string) string {rt.P("fixture.go:1113:6 ctrl_2__ref_text")
	return fmt.Sprint(v)
}

func ctrl_2__ref_view(s string) string {rt.P("fixture.go:1117:6 ctrl_2__ref_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:1126:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:1130:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__ref_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_2__ref_view(s)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_fmt_gostring_method__call": flow_fmt_gostring_method__call,
	"flow_fmt_gostring_method__generic": flow_fmt_gostring_method__generic,
	"flow_fmt_gostring_method__file": flow_fmt_gostring_method__file,
	"flow_fmt_gostring_method__pkg": flow_fmt_gostring_method__pkg,
	"flow_fmt_gostring_method__closure": flow_fmt_gostring_method__closure,
	"flow_fmt_gostring_method__iface": flow_fmt_gostring_method__iface,
	"flow_fmt_gostring_method__field": flow_fmt_gostring_method__field,
	"flow_fmt_gostring_method__elem": flow_fmt_gostring_method__elem,
	"flow_fmt_gostring_method__ref": flow_fmt_gostring_method__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_fmt_gostring_method_string__call": flow_fmt_gostring_method_string__call,
	"flow_fmt_gostring_method_string__generic": flow_fmt_gostring_method_string__generic,
	"flow_fmt_gostring_method_string__file": flow_fmt_gostring_method_string__file,
	"flow_fmt_gostring_method_string__pkg": flow_fmt_gostring_method_string__pkg,
	"flow_fmt_gostring_method_string__closure": flow_fmt_gostring_method_string__closure,
	"flow_fmt_gostring_method_string__iface": flow_fmt_gostring_method_string__iface,
	"flow_fmt_gostring_method_string__field": flow_fmt_gostring_method_string__field,
	"flow_fmt_gostring_method_string__elem": flow_fmt_gostring_method_string__elem,
	"flow_fmt_gostring_method_string__ref": flow_fmt_gostring_method_string__ref,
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
