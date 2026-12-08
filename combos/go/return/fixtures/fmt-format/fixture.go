package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/fmt-format/carrier"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_fmt_format_method__call_f struct{ n int }

func (t flow_fmt_format_method__call_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:18:41 flow_fmt_format_method__call_f.Format")
	txt := flow_fmt_format_method__call_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__call_text(v int) string {rt.P("fixture.go:24:6 flow_fmt_format_method__call_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__call_view(s string) int {rt.P("fixture.go:28:6 flow_fmt_format_method__call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:37:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__call_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__call_view(s)
	return r
}

func flow_fmt_format_method__call() {rt.P("fixture.go:47:6 flow_fmt_format_method__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flow_fmt_format_method__generic_f struct{ n int }

func (t flow_fmt_format_method__generic_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:55:44 flow_fmt_format_method__generic_f.Format")
	txt := flow_fmt_format_method__generic_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__generic_text(v int) string {rt.P("fixture.go:61:6 flow_fmt_format_method__generic_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__generic_view(s string) int {rt.P("fixture.go:65:6 flow_fmt_format_method__generic_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_format_method__generic() {rt.P("fixture.go:74:6 flow_fmt_format_method__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:80:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__generic_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__generic_view(s)
	return r
}

type flow_fmt_format_method__file_f struct{ n int }

func (t flow_fmt_format_method__file_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:93:41 flow_fmt_format_method__file_f.Format")
	txt := flow_fmt_format_method__file_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__file_text(v int) string {rt.P("fixture.go:99:6 flow_fmt_format_method__file_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__file_view(s string) int {rt.P("fixture.go:103:6 flow_fmt_format_method__file_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_format_method__file() {rt.P("fixture.go:112:6 flow_fmt_format_method__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_fmt_format_method__pkg() {rt.P("fixture.go:118:6 flow_fmt_format_method__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flow_fmt_format_method__closure_f struct{ n int }

func (t flow_fmt_format_method__closure_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:126:44 flow_fmt_format_method__closure_f.Format")
	txt := flow_fmt_format_method__closure_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__closure_text(v int) string {rt.P("fixture.go:132:6 flow_fmt_format_method__closure_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__closure_view(s string) int {rt.P("fixture.go:136:6 flow_fmt_format_method__closure_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_format_method__closure() {rt.P("fixture.go:145:6 flow_fmt_format_method__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:147:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		t := flow_fmt_format_method__closure_f{n: x}
		s := fmt.Sprint(t)
		r := flow_fmt_format_method__closure_view(s)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flow_fmt_format_method__iface_f struct{ n int }

func (t flow_fmt_format_method__iface_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:162:42 flow_fmt_format_method__iface_f.Format")
	txt := flow_fmt_format_method__iface_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__iface_text(v int) string {rt.P("fixture.go:168:6 flow_fmt_format_method__iface_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__iface_view(s string) int {rt.P("fixture.go:172:6 flow_fmt_format_method__iface_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:185:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__iface_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__iface_view(s)
	return r
}

func flow_fmt_format_method__iface() {rt.P("fixture.go:195:6 flow_fmt_format_method__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_fmt_format_method__field_f struct{ n int }

func (t flow_fmt_format_method__field_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:204:42 flow_fmt_format_method__field_f.Format")
	txt := flow_fmt_format_method__field_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__field_text(v int) string {rt.P("fixture.go:210:6 flow_fmt_format_method__field_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__field_view(s string) int {rt.P("fixture.go:214:6 flow_fmt_format_method__field_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:225:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__field_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__field_view(s)
	ctxB.f = r
}

func flow_fmt_format_method__field() {rt.P("fixture.go:235:6 flow_fmt_format_method__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_fmt_format_method__elem_f struct{ n int }

func (t flow_fmt_format_method__elem_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:245:41 flow_fmt_format_method__elem_f.Format")
	txt := flow_fmt_format_method__elem_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__elem_text(v int) string {rt.P("fixture.go:251:6 flow_fmt_format_method__elem_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__elem_view(s string) int {rt.P("fixture.go:255:6 flow_fmt_format_method__elem_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:264:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__elem_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__elem_view(s)
	return []int{r}
}

func flow_fmt_format_method__elem() {rt.P("fixture.go:274:6 flow_fmt_format_method__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_fmt_format_method__ref_f struct{ n int }

func (t flow_fmt_format_method__ref_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:283:40 flow_fmt_format_method__ref_f.Format")
	txt := flow_fmt_format_method__ref_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__ref_text(v int) string {rt.P("fixture.go:289:6 flow_fmt_format_method__ref_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__ref_view(s string) int {rt.P("fixture.go:293:6 flow_fmt_format_method__ref_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:302:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__ref_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__ref_view(s)
	*ctxO = r
}

func flow_fmt_format_method__ref() {rt.P("fixture.go:312:6 flow_fmt_format_method__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_f struct{ n int }

func (t ctrl_1__call_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:322:25 ctrl_1__call_f.Format")
	txt := ctrl_1__call_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__call_text(v int) string {rt.P("fixture.go:328:6 ctrl_1__call_text")
	return fmt.Sprint(v)
}

func ctrl_1__call_view(s string) int {rt.P("fixture.go:332:6 ctrl_1__call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:341:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__call_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__call_view(s)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:351:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_f struct{ n int }

func (t ctrl_1__generic_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:359:28 ctrl_1__generic_f.Format")
	txt := ctrl_1__generic_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__generic_text(v int) string {rt.P("fixture.go:365:6 ctrl_1__generic_text")
	return fmt.Sprint(v)
}

func ctrl_1__generic_view(s string) int {rt.P("fixture.go:369:6 ctrl_1__generic_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:378:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:384:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__generic_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__generic_view(s)
	return r
}

type ctrl_1__file_f struct{ n int }

func (t ctrl_1__file_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:397:25 ctrl_1__file_f.Format")
	txt := ctrl_1__file_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__file_text(v int) string {rt.P("fixture.go:403:6 ctrl_1__file_text")
	return fmt.Sprint(v)
}

func ctrl_1__file_view(s string) int {rt.P("fixture.go:407:6 ctrl_1__file_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__file() {rt.P("fixture.go:416:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:422:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type ctrl_1__closure_f struct{ n int }

func (t ctrl_1__closure_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:430:28 ctrl_1__closure_f.Format")
	txt := ctrl_1__closure_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__closure_text(v int) string {rt.P("fixture.go:436:6 ctrl_1__closure_text")
	return fmt.Sprint(v)
}

func ctrl_1__closure_view(s string) int {rt.P("fixture.go:440:6 ctrl_1__closure_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:449:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:451:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		t := ctrl_1__closure_f{n: x}
		s := fmt.Sprint(t)
		r := ctrl_1__closure_view(s)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctrl_1__iface_f struct{ n int }

func (t ctrl_1__iface_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:466:26 ctrl_1__iface_f.Format")
	txt := ctrl_1__iface_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__iface_text(v int) string {rt.P("fixture.go:472:6 ctrl_1__iface_text")
	return fmt.Sprint(v)
}

func ctrl_1__iface_view(s string) int {rt.P("fixture.go:476:6 ctrl_1__iface_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:489:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__iface_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__iface_view(s)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:499:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_f struct{ n int }

func (t ctrl_1__field_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:508:26 ctrl_1__field_f.Format")
	txt := ctrl_1__field_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__field_text(v int) string {rt.P("fixture.go:514:6 ctrl_1__field_text")
	return fmt.Sprint(v)
}

func ctrl_1__field_view(s string) int {rt.P("fixture.go:518:6 ctrl_1__field_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:529:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__field_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__field_view(s)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:539:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_f struct{ n int }

func (t ctrl_1__elem_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:549:25 ctrl_1__elem_f.Format")
	txt := ctrl_1__elem_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__elem_text(v int) string {rt.P("fixture.go:555:6 ctrl_1__elem_text")
	return fmt.Sprint(v)
}

func ctrl_1__elem_view(s string) int {rt.P("fixture.go:559:6 ctrl_1__elem_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:568:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__elem_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__elem_view(s)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:578:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_f struct{ n int }

func (t ctrl_1__ref_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:587:24 ctrl_1__ref_f.Format")
	txt := ctrl_1__ref_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__ref_text(v int) string {rt.P("fixture.go:593:6 ctrl_1__ref_text")
	return fmt.Sprint(v)
}

func ctrl_1__ref_view(s string) int {rt.P("fixture.go:597:6 ctrl_1__ref_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:606:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__ref_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__ref_view(s)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:616:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_fmt_format_method__call": flow_fmt_format_method__call,
	"flow_fmt_format_method__generic": flow_fmt_format_method__generic,
	"flow_fmt_format_method__file": flow_fmt_format_method__file,
	"flow_fmt_format_method__pkg": flow_fmt_format_method__pkg,
	"flow_fmt_format_method__closure": flow_fmt_format_method__closure,
	"flow_fmt_format_method__iface": flow_fmt_format_method__iface,
	"flow_fmt_format_method__field": flow_fmt_format_method__field,
	"flow_fmt_format_method__elem": flow_fmt_format_method__elem,
	"flow_fmt_format_method__ref": flow_fmt_format_method__ref,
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
