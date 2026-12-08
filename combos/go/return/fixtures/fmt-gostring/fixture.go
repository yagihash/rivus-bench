package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/fmt-gostring/carrier"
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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:36:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__call_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__call_view(s)
	return r
}

func flow_fmt_gostring_method__call() {rt.P("fixture.go:46:6 flow_fmt_gostring_method__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flow_fmt_gostring_method__generic_gs struct{ n int }

func (t flow_fmt_gostring_method__generic_gs) GoString() string {rt.P("fixture.go:54:47 flow_fmt_gostring_method__generic_gs.GoString")
	txt := flow_fmt_gostring_method__generic_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__generic_text(v int) string {rt.P("fixture.go:59:6 flow_fmt_gostring_method__generic_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__generic_view(s string) int {rt.P("fixture.go:63:6 flow_fmt_gostring_method__generic_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_gostring_method__generic() {rt.P("fixture.go:72:6 flow_fmt_gostring_method__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:78:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__generic_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__generic_view(s)
	return r
}

type flow_fmt_gostring_method__file_gs struct{ n int }

func (t flow_fmt_gostring_method__file_gs) GoString() string {rt.P("fixture.go:91:44 flow_fmt_gostring_method__file_gs.GoString")
	txt := flow_fmt_gostring_method__file_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__file_text(v int) string {rt.P("fixture.go:96:6 flow_fmt_gostring_method__file_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__file_view(s string) int {rt.P("fixture.go:100:6 flow_fmt_gostring_method__file_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_gostring_method__file() {rt.P("fixture.go:109:6 flow_fmt_gostring_method__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_fmt_gostring_method__pkg() {rt.P("fixture.go:115:6 flow_fmt_gostring_method__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flow_fmt_gostring_method__closure_gs struct{ n int }

func (t flow_fmt_gostring_method__closure_gs) GoString() string {rt.P("fixture.go:123:47 flow_fmt_gostring_method__closure_gs.GoString")
	txt := flow_fmt_gostring_method__closure_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__closure_text(v int) string {rt.P("fixture.go:128:6 flow_fmt_gostring_method__closure_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__closure_view(s string) int {rt.P("fixture.go:132:6 flow_fmt_gostring_method__closure_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_gostring_method__closure() {rt.P("fixture.go:141:6 flow_fmt_gostring_method__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:143:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		t := flow_fmt_gostring_method__closure_gs{n: x}
		s := fmt.Sprintf("%#v", t)
		r := flow_fmt_gostring_method__closure_view(s)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flow_fmt_gostring_method__iface_gs struct{ n int }

func (t flow_fmt_gostring_method__iface_gs) GoString() string {rt.P("fixture.go:158:45 flow_fmt_gostring_method__iface_gs.GoString")
	txt := flow_fmt_gostring_method__iface_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__iface_text(v int) string {rt.P("fixture.go:163:6 flow_fmt_gostring_method__iface_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__iface_view(s string) int {rt.P("fixture.go:167:6 flow_fmt_gostring_method__iface_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:180:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__iface_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__iface_view(s)
	return r
}

func flow_fmt_gostring_method__iface() {rt.P("fixture.go:190:6 flow_fmt_gostring_method__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_fmt_gostring_method__field_gs struct{ n int }

func (t flow_fmt_gostring_method__field_gs) GoString() string {rt.P("fixture.go:199:45 flow_fmt_gostring_method__field_gs.GoString")
	txt := flow_fmt_gostring_method__field_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__field_text(v int) string {rt.P("fixture.go:204:6 flow_fmt_gostring_method__field_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__field_view(s string) int {rt.P("fixture.go:208:6 flow_fmt_gostring_method__field_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:219:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__field_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__field_view(s)
	ctxB.f = r
}

func flow_fmt_gostring_method__field() {rt.P("fixture.go:229:6 flow_fmt_gostring_method__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_fmt_gostring_method__elem_gs struct{ n int }

func (t flow_fmt_gostring_method__elem_gs) GoString() string {rt.P("fixture.go:239:44 flow_fmt_gostring_method__elem_gs.GoString")
	txt := flow_fmt_gostring_method__elem_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__elem_text(v int) string {rt.P("fixture.go:244:6 flow_fmt_gostring_method__elem_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__elem_view(s string) int {rt.P("fixture.go:248:6 flow_fmt_gostring_method__elem_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:257:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__elem_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__elem_view(s)
	return []int{r}
}

func flow_fmt_gostring_method__elem() {rt.P("fixture.go:267:6 flow_fmt_gostring_method__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_fmt_gostring_method__ref_gs struct{ n int }

func (t flow_fmt_gostring_method__ref_gs) GoString() string {rt.P("fixture.go:276:43 flow_fmt_gostring_method__ref_gs.GoString")
	txt := flow_fmt_gostring_method__ref_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__ref_text(v int) string {rt.P("fixture.go:281:6 flow_fmt_gostring_method__ref_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__ref_view(s string) int {rt.P("fixture.go:285:6 flow_fmt_gostring_method__ref_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:294:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__ref_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__ref_view(s)
	*ctxO = r
}

func flow_fmt_gostring_method__ref() {rt.P("fixture.go:304:6 flow_fmt_gostring_method__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_gs struct{ n int }

func (t ctrl_1__call_gs) GoString() string {rt.P("fixture.go:314:26 ctrl_1__call_gs.GoString")
	txt := ctrl_1__call_text(t.n)
	return "g" + txt
}

func ctrl_1__call_text(v int) string {rt.P("fixture.go:319:6 ctrl_1__call_text")
	return fmt.Sprint(v)
}

func ctrl_1__call_view(s string) int {rt.P("fixture.go:323:6 ctrl_1__call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:332:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__call_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__call_view(s)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:342:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_gs struct{ n int }

func (t ctrl_1__generic_gs) GoString() string {rt.P("fixture.go:350:29 ctrl_1__generic_gs.GoString")
	txt := ctrl_1__generic_text(t.n)
	return "g" + txt
}

func ctrl_1__generic_text(v int) string {rt.P("fixture.go:355:6 ctrl_1__generic_text")
	return fmt.Sprint(v)
}

func ctrl_1__generic_view(s string) int {rt.P("fixture.go:359:6 ctrl_1__generic_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:368:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:374:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__generic_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__generic_view(s)
	return r
}

type ctrl_1__file_gs struct{ n int }

func (t ctrl_1__file_gs) GoString() string {rt.P("fixture.go:387:26 ctrl_1__file_gs.GoString")
	txt := ctrl_1__file_text(t.n)
	return "g" + txt
}

func ctrl_1__file_text(v int) string {rt.P("fixture.go:392:6 ctrl_1__file_text")
	return fmt.Sprint(v)
}

func ctrl_1__file_view(s string) int {rt.P("fixture.go:396:6 ctrl_1__file_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__file() {rt.P("fixture.go:405:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:411:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type ctrl_1__closure_gs struct{ n int }

func (t ctrl_1__closure_gs) GoString() string {rt.P("fixture.go:419:29 ctrl_1__closure_gs.GoString")
	txt := ctrl_1__closure_text(t.n)
	return "g" + txt
}

func ctrl_1__closure_text(v int) string {rt.P("fixture.go:424:6 ctrl_1__closure_text")
	return fmt.Sprint(v)
}

func ctrl_1__closure_view(s string) int {rt.P("fixture.go:428:6 ctrl_1__closure_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:437:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:439:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		t := ctrl_1__closure_gs{n: x}
		s := fmt.Sprintf("%#v", t)
		r := ctrl_1__closure_view(s)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctrl_1__iface_gs struct{ n int }

func (t ctrl_1__iface_gs) GoString() string {rt.P("fixture.go:454:27 ctrl_1__iface_gs.GoString")
	txt := ctrl_1__iface_text(t.n)
	return "g" + txt
}

func ctrl_1__iface_text(v int) string {rt.P("fixture.go:459:6 ctrl_1__iface_text")
	return fmt.Sprint(v)
}

func ctrl_1__iface_view(s string) int {rt.P("fixture.go:463:6 ctrl_1__iface_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:476:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__iface_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__iface_view(s)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:486:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_gs struct{ n int }

func (t ctrl_1__field_gs) GoString() string {rt.P("fixture.go:495:27 ctrl_1__field_gs.GoString")
	txt := ctrl_1__field_text(t.n)
	return "g" + txt
}

func ctrl_1__field_text(v int) string {rt.P("fixture.go:500:6 ctrl_1__field_text")
	return fmt.Sprint(v)
}

func ctrl_1__field_view(s string) int {rt.P("fixture.go:504:6 ctrl_1__field_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:515:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__field_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__field_view(s)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:525:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_gs struct{ n int }

func (t ctrl_1__elem_gs) GoString() string {rt.P("fixture.go:535:26 ctrl_1__elem_gs.GoString")
	txt := ctrl_1__elem_text(t.n)
	return "g" + txt
}

func ctrl_1__elem_text(v int) string {rt.P("fixture.go:540:6 ctrl_1__elem_text")
	return fmt.Sprint(v)
}

func ctrl_1__elem_view(s string) int {rt.P("fixture.go:544:6 ctrl_1__elem_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:553:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__elem_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__elem_view(s)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:563:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_gs struct{ n int }

func (t ctrl_1__ref_gs) GoString() string {rt.P("fixture.go:572:25 ctrl_1__ref_gs.GoString")
	txt := ctrl_1__ref_text(t.n)
	return "g" + txt
}

func ctrl_1__ref_text(v int) string {rt.P("fixture.go:577:6 ctrl_1__ref_text")
	return fmt.Sprint(v)
}

func ctrl_1__ref_view(s string) int {rt.P("fixture.go:581:6 ctrl_1__ref_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:590:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__ref_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__ref_view(s)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:600:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
