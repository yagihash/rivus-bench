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
}
