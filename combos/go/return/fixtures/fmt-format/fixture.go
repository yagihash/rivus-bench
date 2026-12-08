package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_fmt_format_method__call_f struct{ n int }

func (t flow_fmt_format_method__call_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:17:41 flow_fmt_format_method__call_f.Format")
	txt := flow_fmt_format_method__call_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__call_text(v int) string {rt.P("fixture.go:23:6 flow_fmt_format_method__call_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__call_view(s string) int {rt.P("fixture.go:27:6 flow_fmt_format_method__call_view")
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
	t := flow_fmt_format_method__call_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__call_view(s)
	return r
}

func flow_fmt_format_method__call() {rt.P("fixture.go:46:6 flow_fmt_format_method__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flow_fmt_format_method__generic_f struct{ n int }

func (t flow_fmt_format_method__generic_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:54:44 flow_fmt_format_method__generic_f.Format")
	txt := flow_fmt_format_method__generic_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__generic_text(v int) string {rt.P("fixture.go:60:6 flow_fmt_format_method__generic_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__generic_view(s string) int {rt.P("fixture.go:64:6 flow_fmt_format_method__generic_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_format_method__generic() {rt.P("fixture.go:73:6 flow_fmt_format_method__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:79:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__generic_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__generic_view(s)
	return r
}

type flow_fmt_format_method__closure_f struct{ n int }

func (t flow_fmt_format_method__closure_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:92:44 flow_fmt_format_method__closure_f.Format")
	txt := flow_fmt_format_method__closure_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__closure_text(v int) string {rt.P("fixture.go:98:6 flow_fmt_format_method__closure_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__closure_view(s string) int {rt.P("fixture.go:102:6 flow_fmt_format_method__closure_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_format_method__closure() {rt.P("fixture.go:111:6 flow_fmt_format_method__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:113:11 func-lit")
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

func (t flow_fmt_format_method__iface_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:128:42 flow_fmt_format_method__iface_f.Format")
	txt := flow_fmt_format_method__iface_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__iface_text(v int) string {rt.P("fixture.go:134:6 flow_fmt_format_method__iface_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__iface_view(s string) int {rt.P("fixture.go:138:6 flow_fmt_format_method__iface_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:151:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__iface_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__iface_view(s)
	return r
}

func flow_fmt_format_method__iface() {rt.P("fixture.go:161:6 flow_fmt_format_method__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_fmt_format_method__field_f struct{ n int }

func (t flow_fmt_format_method__field_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:170:42 flow_fmt_format_method__field_f.Format")
	txt := flow_fmt_format_method__field_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__field_text(v int) string {rt.P("fixture.go:176:6 flow_fmt_format_method__field_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__field_view(s string) int {rt.P("fixture.go:180:6 flow_fmt_format_method__field_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:191:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__field_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__field_view(s)
	ctxB.f = r
}

func flow_fmt_format_method__field() {rt.P("fixture.go:201:6 flow_fmt_format_method__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_fmt_format_method__elem_f struct{ n int }

func (t flow_fmt_format_method__elem_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:211:41 flow_fmt_format_method__elem_f.Format")
	txt := flow_fmt_format_method__elem_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__elem_text(v int) string {rt.P("fixture.go:217:6 flow_fmt_format_method__elem_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__elem_view(s string) int {rt.P("fixture.go:221:6 flow_fmt_format_method__elem_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:230:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__elem_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__elem_view(s)
	return []int{r}
}

func flow_fmt_format_method__elem() {rt.P("fixture.go:240:6 flow_fmt_format_method__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_fmt_format_method__ref_f struct{ n int }

func (t flow_fmt_format_method__ref_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:249:40 flow_fmt_format_method__ref_f.Format")
	txt := flow_fmt_format_method__ref_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__ref_text(v int) string {rt.P("fixture.go:255:6 flow_fmt_format_method__ref_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__ref_view(s string) int {rt.P("fixture.go:259:6 flow_fmt_format_method__ref_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:268:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__ref_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__ref_view(s)
	*ctxO = r
}

func flow_fmt_format_method__ref() {rt.P("fixture.go:278:6 flow_fmt_format_method__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_f struct{ n int }

func (t ctrl_1__call_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:288:25 ctrl_1__call_f.Format")
	txt := ctrl_1__call_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__call_text(v int) string {rt.P("fixture.go:294:6 ctrl_1__call_text")
	return fmt.Sprint(v)
}

func ctrl_1__call_view(s string) int {rt.P("fixture.go:298:6 ctrl_1__call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:307:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__call_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__call_view(s)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:317:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_f struct{ n int }

func (t ctrl_1__generic_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:325:28 ctrl_1__generic_f.Format")
	txt := ctrl_1__generic_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__generic_text(v int) string {rt.P("fixture.go:331:6 ctrl_1__generic_text")
	return fmt.Sprint(v)
}

func ctrl_1__generic_view(s string) int {rt.P("fixture.go:335:6 ctrl_1__generic_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:344:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:350:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__generic_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__generic_view(s)
	return r
}

type ctrl_1__closure_f struct{ n int }

func (t ctrl_1__closure_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:363:28 ctrl_1__closure_f.Format")
	txt := ctrl_1__closure_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__closure_text(v int) string {rt.P("fixture.go:369:6 ctrl_1__closure_text")
	return fmt.Sprint(v)
}

func ctrl_1__closure_view(s string) int {rt.P("fixture.go:373:6 ctrl_1__closure_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:382:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:384:11 func-lit")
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

func (t ctrl_1__iface_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:399:26 ctrl_1__iface_f.Format")
	txt := ctrl_1__iface_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__iface_text(v int) string {rt.P("fixture.go:405:6 ctrl_1__iface_text")
	return fmt.Sprint(v)
}

func ctrl_1__iface_view(s string) int {rt.P("fixture.go:409:6 ctrl_1__iface_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:422:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__iface_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__iface_view(s)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:432:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_f struct{ n int }

func (t ctrl_1__field_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:441:26 ctrl_1__field_f.Format")
	txt := ctrl_1__field_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__field_text(v int) string {rt.P("fixture.go:447:6 ctrl_1__field_text")
	return fmt.Sprint(v)
}

func ctrl_1__field_view(s string) int {rt.P("fixture.go:451:6 ctrl_1__field_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:462:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__field_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__field_view(s)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:472:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_f struct{ n int }

func (t ctrl_1__elem_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:482:25 ctrl_1__elem_f.Format")
	txt := ctrl_1__elem_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__elem_text(v int) string {rt.P("fixture.go:488:6 ctrl_1__elem_text")
	return fmt.Sprint(v)
}

func ctrl_1__elem_view(s string) int {rt.P("fixture.go:492:6 ctrl_1__elem_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:501:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__elem_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__elem_view(s)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:511:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_f struct{ n int }

func (t ctrl_1__ref_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:520:24 ctrl_1__ref_f.Format")
	txt := ctrl_1__ref_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__ref_text(v int) string {rt.P("fixture.go:526:6 ctrl_1__ref_text")
	return fmt.Sprint(v)
}

func ctrl_1__ref_view(s string) int {rt.P("fixture.go:530:6 ctrl_1__ref_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:539:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__ref_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__ref_view(s)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:549:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_fmt_format_method__call": flow_fmt_format_method__call,
	"flow_fmt_format_method__generic": flow_fmt_format_method__generic,
	"flow_fmt_format_method__closure": flow_fmt_format_method__closure,
	"flow_fmt_format_method__iface": flow_fmt_format_method__iface,
	"flow_fmt_format_method__field": flow_fmt_format_method__field,
	"flow_fmt_format_method__elem": flow_fmt_format_method__elem,
	"flow_fmt_format_method__ref": flow_fmt_format_method__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
