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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:36:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__call_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__call_view(s)
	sink(r)
}

func flow_fmt_format_method__call() {rt.P("fixture.go:46:6 flow_fmt_format_method__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flow_fmt_format_method__generic_f struct{ n int }

func (t flow_fmt_format_method__generic_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:53:44 flow_fmt_format_method__generic_f.Format")
	txt := flow_fmt_format_method__generic_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__generic_text(v int) string {rt.P("fixture.go:59:6 flow_fmt_format_method__generic_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__generic_view(s string) int {rt.P("fixture.go:63:6 flow_fmt_format_method__generic_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_format_method__generic() {rt.P("fixture.go:72:6 flow_fmt_format_method__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:77:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__generic_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__generic_view(s)
	sink(r)
}

type flow_fmt_format_method__closure_f struct{ n int }

func (t flow_fmt_format_method__closure_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:90:44 flow_fmt_format_method__closure_f.Format")
	txt := flow_fmt_format_method__closure_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__closure_text(v int) string {rt.P("fixture.go:96:6 flow_fmt_format_method__closure_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__closure_view(s string) int {rt.P("fixture.go:100:6 flow_fmt_format_method__closure_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_format_method__closure() {rt.P("fixture.go:109:6 flow_fmt_format_method__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:111:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		t := flow_fmt_format_method__closure_f{n: x}
		s := fmt.Sprint(t)
		r := flow_fmt_format_method__closure_view(s)
		sink(r)
	}
	ctxCl()
}

type flow_fmt_format_method__iface_f struct{ n int }

func (t flow_fmt_format_method__iface_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:125:42 flow_fmt_format_method__iface_f.Format")
	txt := flow_fmt_format_method__iface_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__iface_text(v int) string {rt.P("fixture.go:131:6 flow_fmt_format_method__iface_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__iface_view(s string) int {rt.P("fixture.go:135:6 flow_fmt_format_method__iface_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:148:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__iface_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__iface_view(s)
	sink(r)
}

func flow_fmt_format_method__iface() {rt.P("fixture.go:158:6 flow_fmt_format_method__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_fmt_format_method__field_f struct{ n int }

func (t flow_fmt_format_method__field_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:166:42 flow_fmt_format_method__field_f.Format")
	txt := flow_fmt_format_method__field_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__field_text(v int) string {rt.P("fixture.go:172:6 flow_fmt_format_method__field_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__field_view(s string) int {rt.P("fixture.go:176:6 flow_fmt_format_method__field_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxBoxE struct{ f int }

func flow_fmt_format_method__field() {rt.P("fixture.go:187:6 flow_fmt_format_method__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__field_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__field_view(s)
	sink(r)
}

type flow_fmt_format_method__elem_f struct{ n int }

func (t flow_fmt_format_method__elem_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:203:41 flow_fmt_format_method__elem_f.Format")
	txt := flow_fmt_format_method__elem_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__elem_text(v int) string {rt.P("fixture.go:209:6 flow_fmt_format_method__elem_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__elem_view(s string) int {rt.P("fixture.go:213:6 flow_fmt_format_method__elem_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_format_method__elem() {rt.P("fixture.go:222:6 flow_fmt_format_method__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__elem_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__elem_view(s)
	sink(r)
}

type flow_fmt_format_method__ref_f struct{ n int }

func (t flow_fmt_format_method__ref_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:237:40 flow_fmt_format_method__ref_f.Format")
	txt := flow_fmt_format_method__ref_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__ref_text(v int) string {rt.P("fixture.go:243:6 flow_fmt_format_method__ref_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__ref_view(s string) int {rt.P("fixture.go:247:6 flow_fmt_format_method__ref_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:256:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_fmt_format_method__ref() {rt.P("fixture.go:260:6 flow_fmt_format_method__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__ref_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__ref_view(s)
	sink(r)
}

type ctrl_1__call_f struct{ n int }

func (t ctrl_1__call_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:276:25 ctrl_1__call_f.Format")
	txt := ctrl_1__call_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__call_text(v int) string {rt.P("fixture.go:282:6 ctrl_1__call_text")
	return fmt.Sprint(v)
}

func ctrl_1__call_view(s string) int {rt.P("fixture.go:286:6 ctrl_1__call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:295:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__call_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__call_view(s)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:305:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_f struct{ n int }

func (t ctrl_1__generic_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:312:28 ctrl_1__generic_f.Format")
	txt := ctrl_1__generic_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__generic_text(v int) string {rt.P("fixture.go:318:6 ctrl_1__generic_text")
	return fmt.Sprint(v)
}

func ctrl_1__generic_view(s string) int {rt.P("fixture.go:322:6 ctrl_1__generic_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:331:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:336:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__generic_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__generic_view(s)
	sink(r)
}

type ctrl_1__closure_f struct{ n int }

func (t ctrl_1__closure_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:349:28 ctrl_1__closure_f.Format")
	txt := ctrl_1__closure_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__closure_text(v int) string {rt.P("fixture.go:355:6 ctrl_1__closure_text")
	return fmt.Sprint(v)
}

func ctrl_1__closure_view(s string) int {rt.P("fixture.go:359:6 ctrl_1__closure_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:368:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:370:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		t := ctrl_1__closure_f{n: x}
		s := fmt.Sprint(t)
		r := ctrl_1__closure_view(s)
		sink(r)
	}
	ctxCl()
}

type ctrl_1__iface_f struct{ n int }

func (t ctrl_1__iface_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:384:26 ctrl_1__iface_f.Format")
	txt := ctrl_1__iface_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__iface_text(v int) string {rt.P("fixture.go:390:6 ctrl_1__iface_text")
	return fmt.Sprint(v)
}

func ctrl_1__iface_view(s string) int {rt.P("fixture.go:394:6 ctrl_1__iface_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:407:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__iface_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__iface_view(s)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:417:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_f struct{ n int }

func (t ctrl_1__field_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:425:26 ctrl_1__field_f.Format")
	txt := ctrl_1__field_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__field_text(v int) string {rt.P("fixture.go:431:6 ctrl_1__field_text")
	return fmt.Sprint(v)
}

func ctrl_1__field_view(s string) int {rt.P("fixture.go:435:6 ctrl_1__field_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:446:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__field_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__field_view(s)
	sink(r)
}

type ctrl_1__elem_f struct{ n int }

func (t ctrl_1__elem_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:462:25 ctrl_1__elem_f.Format")
	txt := ctrl_1__elem_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__elem_text(v int) string {rt.P("fixture.go:468:6 ctrl_1__elem_text")
	return fmt.Sprint(v)
}

func ctrl_1__elem_view(s string) int {rt.P("fixture.go:472:6 ctrl_1__elem_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__elem() {rt.P("fixture.go:481:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__elem_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__elem_view(s)
	sink(r)
}

type ctrl_1__ref_f struct{ n int }

func (t ctrl_1__ref_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:496:24 ctrl_1__ref_f.Format")
	txt := ctrl_1__ref_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__ref_text(v int) string {rt.P("fixture.go:502:6 ctrl_1__ref_text")
	return fmt.Sprint(v)
}

func ctrl_1__ref_view(s string) int {rt.P("fixture.go:506:6 ctrl_1__ref_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:515:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:519:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__ref_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__ref_view(s)
	sink(r)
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
