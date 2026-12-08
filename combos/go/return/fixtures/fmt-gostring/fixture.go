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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:35:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__call_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__call_view(s)
	return r
}

func flow_fmt_gostring_method__call() {rt.P("fixture.go:45:6 flow_fmt_gostring_method__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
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
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:77:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__generic_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__generic_view(s)
	return r
}

type flow_fmt_gostring_method__closure_gs struct{ n int }

func (t flow_fmt_gostring_method__closure_gs) GoString() string {rt.P("fixture.go:90:47 flow_fmt_gostring_method__closure_gs.GoString")
	txt := flow_fmt_gostring_method__closure_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__closure_text(v int) string {rt.P("fixture.go:95:6 flow_fmt_gostring_method__closure_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__closure_view(s string) int {rt.P("fixture.go:99:6 flow_fmt_gostring_method__closure_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_gostring_method__closure() {rt.P("fixture.go:108:6 flow_fmt_gostring_method__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:110:11 func-lit")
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

func (t flow_fmt_gostring_method__iface_gs) GoString() string {rt.P("fixture.go:125:45 flow_fmt_gostring_method__iface_gs.GoString")
	txt := flow_fmt_gostring_method__iface_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__iface_text(v int) string {rt.P("fixture.go:130:6 flow_fmt_gostring_method__iface_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__iface_view(s string) int {rt.P("fixture.go:134:6 flow_fmt_gostring_method__iface_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:147:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__iface_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__iface_view(s)
	return r
}

func flow_fmt_gostring_method__iface() {rt.P("fixture.go:157:6 flow_fmt_gostring_method__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_fmt_gostring_method__field_gs struct{ n int }

func (t flow_fmt_gostring_method__field_gs) GoString() string {rt.P("fixture.go:166:45 flow_fmt_gostring_method__field_gs.GoString")
	txt := flow_fmt_gostring_method__field_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__field_text(v int) string {rt.P("fixture.go:171:6 flow_fmt_gostring_method__field_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__field_view(s string) int {rt.P("fixture.go:175:6 flow_fmt_gostring_method__field_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:186:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__field_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__field_view(s)
	ctxB.f = r
}

func flow_fmt_gostring_method__field() {rt.P("fixture.go:196:6 flow_fmt_gostring_method__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_fmt_gostring_method__elem_gs struct{ n int }

func (t flow_fmt_gostring_method__elem_gs) GoString() string {rt.P("fixture.go:206:44 flow_fmt_gostring_method__elem_gs.GoString")
	txt := flow_fmt_gostring_method__elem_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__elem_text(v int) string {rt.P("fixture.go:211:6 flow_fmt_gostring_method__elem_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__elem_view(s string) int {rt.P("fixture.go:215:6 flow_fmt_gostring_method__elem_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:224:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__elem_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__elem_view(s)
	return []int{r}
}

func flow_fmt_gostring_method__elem() {rt.P("fixture.go:234:6 flow_fmt_gostring_method__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_fmt_gostring_method__ref_gs struct{ n int }

func (t flow_fmt_gostring_method__ref_gs) GoString() string {rt.P("fixture.go:243:43 flow_fmt_gostring_method__ref_gs.GoString")
	txt := flow_fmt_gostring_method__ref_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__ref_text(v int) string {rt.P("fixture.go:248:6 flow_fmt_gostring_method__ref_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__ref_view(s string) int {rt.P("fixture.go:252:6 flow_fmt_gostring_method__ref_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:261:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__ref_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__ref_view(s)
	*ctxO = r
}

func flow_fmt_gostring_method__ref() {rt.P("fixture.go:271:6 flow_fmt_gostring_method__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_gs struct{ n int }

func (t ctrl_1__call_gs) GoString() string {rt.P("fixture.go:281:26 ctrl_1__call_gs.GoString")
	txt := ctrl_1__call_text(t.n)
	return "g" + txt
}

func ctrl_1__call_text(v int) string {rt.P("fixture.go:286:6 ctrl_1__call_text")
	return fmt.Sprint(v)
}

func ctrl_1__call_view(s string) int {rt.P("fixture.go:290:6 ctrl_1__call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:299:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__call_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__call_view(s)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:309:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_gs struct{ n int }

func (t ctrl_1__generic_gs) GoString() string {rt.P("fixture.go:317:29 ctrl_1__generic_gs.GoString")
	txt := ctrl_1__generic_text(t.n)
	return "g" + txt
}

func ctrl_1__generic_text(v int) string {rt.P("fixture.go:322:6 ctrl_1__generic_text")
	return fmt.Sprint(v)
}

func ctrl_1__generic_view(s string) int {rt.P("fixture.go:326:6 ctrl_1__generic_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:335:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:341:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__generic_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__generic_view(s)
	return r
}

type ctrl_1__closure_gs struct{ n int }

func (t ctrl_1__closure_gs) GoString() string {rt.P("fixture.go:354:29 ctrl_1__closure_gs.GoString")
	txt := ctrl_1__closure_text(t.n)
	return "g" + txt
}

func ctrl_1__closure_text(v int) string {rt.P("fixture.go:359:6 ctrl_1__closure_text")
	return fmt.Sprint(v)
}

func ctrl_1__closure_view(s string) int {rt.P("fixture.go:363:6 ctrl_1__closure_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:372:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:374:11 func-lit")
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

func (t ctrl_1__iface_gs) GoString() string {rt.P("fixture.go:389:27 ctrl_1__iface_gs.GoString")
	txt := ctrl_1__iface_text(t.n)
	return "g" + txt
}

func ctrl_1__iface_text(v int) string {rt.P("fixture.go:394:6 ctrl_1__iface_text")
	return fmt.Sprint(v)
}

func ctrl_1__iface_view(s string) int {rt.P("fixture.go:398:6 ctrl_1__iface_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:411:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__iface_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__iface_view(s)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:421:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_gs struct{ n int }

func (t ctrl_1__field_gs) GoString() string {rt.P("fixture.go:430:27 ctrl_1__field_gs.GoString")
	txt := ctrl_1__field_text(t.n)
	return "g" + txt
}

func ctrl_1__field_text(v int) string {rt.P("fixture.go:435:6 ctrl_1__field_text")
	return fmt.Sprint(v)
}

func ctrl_1__field_view(s string) int {rt.P("fixture.go:439:6 ctrl_1__field_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:450:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__field_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__field_view(s)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:460:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_gs struct{ n int }

func (t ctrl_1__elem_gs) GoString() string {rt.P("fixture.go:470:26 ctrl_1__elem_gs.GoString")
	txt := ctrl_1__elem_text(t.n)
	return "g" + txt
}

func ctrl_1__elem_text(v int) string {rt.P("fixture.go:475:6 ctrl_1__elem_text")
	return fmt.Sprint(v)
}

func ctrl_1__elem_view(s string) int {rt.P("fixture.go:479:6 ctrl_1__elem_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:488:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__elem_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__elem_view(s)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:498:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_gs struct{ n int }

func (t ctrl_1__ref_gs) GoString() string {rt.P("fixture.go:507:25 ctrl_1__ref_gs.GoString")
	txt := ctrl_1__ref_text(t.n)
	return "g" + txt
}

func ctrl_1__ref_text(v int) string {rt.P("fixture.go:512:6 ctrl_1__ref_text")
	return fmt.Sprint(v)
}

func ctrl_1__ref_view(s string) int {rt.P("fixture.go:516:6 ctrl_1__ref_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:525:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__ref_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__ref_view(s)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:535:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
