package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_fmt_gostring_method__call_gs struct{ n int }

func (t flow_fmt_gostring_method__call_gs) GoString() string {rt.P("fixture.go:17:44 flow_fmt_gostring_method__call_gs.GoString")
	txt := flow_fmt_gostring_method__call_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__call_text(v int) string {rt.P("fixture.go:22:6 flow_fmt_gostring_method__call_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__call_view(s string) int {rt.P("fixture.go:26:6 flow_fmt_gostring_method__call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:35:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__call_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__call_view(s)
	sink(r)
}

func flow_fmt_gostring_method__call() {rt.P("fixture.go:45:6 flow_fmt_gostring_method__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flow_fmt_gostring_method__generic_gs struct{ n int }

func (t flow_fmt_gostring_method__generic_gs) GoString() string {rt.P("fixture.go:52:47 flow_fmt_gostring_method__generic_gs.GoString")
	txt := flow_fmt_gostring_method__generic_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__generic_text(v int) string {rt.P("fixture.go:57:6 flow_fmt_gostring_method__generic_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__generic_view(s string) int {rt.P("fixture.go:61:6 flow_fmt_gostring_method__generic_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_gostring_method__generic() {rt.P("fixture.go:70:6 flow_fmt_gostring_method__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:75:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__generic_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__generic_view(s)
	sink(r)
}

type flow_fmt_gostring_method__closure_gs struct{ n int }

func (t flow_fmt_gostring_method__closure_gs) GoString() string {rt.P("fixture.go:88:47 flow_fmt_gostring_method__closure_gs.GoString")
	txt := flow_fmt_gostring_method__closure_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__closure_text(v int) string {rt.P("fixture.go:93:6 flow_fmt_gostring_method__closure_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__closure_view(s string) int {rt.P("fixture.go:97:6 flow_fmt_gostring_method__closure_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_gostring_method__closure() {rt.P("fixture.go:106:6 flow_fmt_gostring_method__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:108:11 func-lit")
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

func (t flow_fmt_gostring_method__iface_gs) GoString() string {rt.P("fixture.go:122:45 flow_fmt_gostring_method__iface_gs.GoString")
	txt := flow_fmt_gostring_method__iface_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__iface_text(v int) string {rt.P("fixture.go:127:6 flow_fmt_gostring_method__iface_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__iface_view(s string) int {rt.P("fixture.go:131:6 flow_fmt_gostring_method__iface_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:144:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__iface_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__iface_view(s)
	sink(r)
}

func flow_fmt_gostring_method__iface() {rt.P("fixture.go:154:6 flow_fmt_gostring_method__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_fmt_gostring_method__field_gs struct{ n int }

func (t flow_fmt_gostring_method__field_gs) GoString() string {rt.P("fixture.go:162:45 flow_fmt_gostring_method__field_gs.GoString")
	txt := flow_fmt_gostring_method__field_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__field_text(v int) string {rt.P("fixture.go:167:6 flow_fmt_gostring_method__field_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__field_view(s string) int {rt.P("fixture.go:171:6 flow_fmt_gostring_method__field_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxBoxE struct{ f int }

func flow_fmt_gostring_method__field() {rt.P("fixture.go:182:6 flow_fmt_gostring_method__field")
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

func (t flow_fmt_gostring_method__elem_gs) GoString() string {rt.P("fixture.go:198:44 flow_fmt_gostring_method__elem_gs.GoString")
	txt := flow_fmt_gostring_method__elem_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__elem_text(v int) string {rt.P("fixture.go:203:6 flow_fmt_gostring_method__elem_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__elem_view(s string) int {rt.P("fixture.go:207:6 flow_fmt_gostring_method__elem_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_gostring_method__elem() {rt.P("fixture.go:216:6 flow_fmt_gostring_method__elem")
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

func (t flow_fmt_gostring_method__ref_gs) GoString() string {rt.P("fixture.go:231:43 flow_fmt_gostring_method__ref_gs.GoString")
	txt := flow_fmt_gostring_method__ref_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__ref_text(v int) string {rt.P("fixture.go:236:6 flow_fmt_gostring_method__ref_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__ref_view(s string) int {rt.P("fixture.go:240:6 flow_fmt_gostring_method__ref_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:249:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_fmt_gostring_method__ref() {rt.P("fixture.go:253:6 flow_fmt_gostring_method__ref")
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

func (t ctrl_1__call_gs) GoString() string {rt.P("fixture.go:269:26 ctrl_1__call_gs.GoString")
	txt := ctrl_1__call_text(t.n)
	return "g" + txt
}

func ctrl_1__call_text(v int) string {rt.P("fixture.go:274:6 ctrl_1__call_text")
	return fmt.Sprint(v)
}

func ctrl_1__call_view(s string) int {rt.P("fixture.go:278:6 ctrl_1__call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:287:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__call_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__call_view(s)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:297:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_gs struct{ n int }

func (t ctrl_1__generic_gs) GoString() string {rt.P("fixture.go:304:29 ctrl_1__generic_gs.GoString")
	txt := ctrl_1__generic_text(t.n)
	return "g" + txt
}

func ctrl_1__generic_text(v int) string {rt.P("fixture.go:309:6 ctrl_1__generic_text")
	return fmt.Sprint(v)
}

func ctrl_1__generic_view(s string) int {rt.P("fixture.go:313:6 ctrl_1__generic_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:322:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:327:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__generic_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__generic_view(s)
	sink(r)
}

type ctrl_1__closure_gs struct{ n int }

func (t ctrl_1__closure_gs) GoString() string {rt.P("fixture.go:340:29 ctrl_1__closure_gs.GoString")
	txt := ctrl_1__closure_text(t.n)
	return "g" + txt
}

func ctrl_1__closure_text(v int) string {rt.P("fixture.go:345:6 ctrl_1__closure_text")
	return fmt.Sprint(v)
}

func ctrl_1__closure_view(s string) int {rt.P("fixture.go:349:6 ctrl_1__closure_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:358:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:360:11 func-lit")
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

func (t ctrl_1__iface_gs) GoString() string {rt.P("fixture.go:374:27 ctrl_1__iface_gs.GoString")
	txt := ctrl_1__iface_text(t.n)
	return "g" + txt
}

func ctrl_1__iface_text(v int) string {rt.P("fixture.go:379:6 ctrl_1__iface_text")
	return fmt.Sprint(v)
}

func ctrl_1__iface_view(s string) int {rt.P("fixture.go:383:6 ctrl_1__iface_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:396:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__iface_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__iface_view(s)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:406:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_gs struct{ n int }

func (t ctrl_1__field_gs) GoString() string {rt.P("fixture.go:414:27 ctrl_1__field_gs.GoString")
	txt := ctrl_1__field_text(t.n)
	return "g" + txt
}

func ctrl_1__field_text(v int) string {rt.P("fixture.go:419:6 ctrl_1__field_text")
	return fmt.Sprint(v)
}

func ctrl_1__field_view(s string) int {rt.P("fixture.go:423:6 ctrl_1__field_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:434:6 ctrl_1__field")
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

func (t ctrl_1__elem_gs) GoString() string {rt.P("fixture.go:450:26 ctrl_1__elem_gs.GoString")
	txt := ctrl_1__elem_text(t.n)
	return "g" + txt
}

func ctrl_1__elem_text(v int) string {rt.P("fixture.go:455:6 ctrl_1__elem_text")
	return fmt.Sprint(v)
}

func ctrl_1__elem_view(s string) int {rt.P("fixture.go:459:6 ctrl_1__elem_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__elem() {rt.P("fixture.go:468:6 ctrl_1__elem")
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

func (t ctrl_1__ref_gs) GoString() string {rt.P("fixture.go:483:25 ctrl_1__ref_gs.GoString")
	txt := ctrl_1__ref_text(t.n)
	return "g" + txt
}

func ctrl_1__ref_text(v int) string {rt.P("fixture.go:488:6 ctrl_1__ref_text")
	return fmt.Sprint(v)
}

func ctrl_1__ref_view(s string) int {rt.P("fixture.go:492:6 ctrl_1__ref_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:501:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:505:6 ctrl_1__ref")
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
	"flow_fmt_gostring_method__closure": flow_fmt_gostring_method__closure,
	"flow_fmt_gostring_method__iface": flow_fmt_gostring_method__iface,
	"flow_fmt_gostring_method__field": flow_fmt_gostring_method__field,
	"flow_fmt_gostring_method__elem": flow_fmt_gostring_method__elem,
	"flow_fmt_gostring_method__ref": flow_fmt_gostring_method__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
