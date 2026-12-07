package main

import (
	"fmt"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/fmt-format/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:37:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__call_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__call_view(s)
	sink(r)
}

func flow_fmt_format_method__call() {rt.P("fixture.go:47:6 flow_fmt_format_method__call")
	ctxS := source()
	ctxCallE(ctxS)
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
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:78:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__generic_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__generic_view(s)
	sink(r)
}

type flow_fmt_format_method__file_f struct{ n int }

func (t flow_fmt_format_method__file_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:91:41 flow_fmt_format_method__file_f.Format")
	txt := flow_fmt_format_method__file_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__file_text(v int) string {rt.P("fixture.go:97:6 flow_fmt_format_method__file_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__file_view(s string) int {rt.P("fixture.go:101:6 flow_fmt_format_method__file_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_format_method__file() {rt.P("fixture.go:110:6 flow_fmt_format_method__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_fmt_format_method__pkg() {rt.P("fixture.go:115:6 flow_fmt_format_method__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flow_fmt_format_method__closure_f struct{ n int }

func (t flow_fmt_format_method__closure_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:122:44 flow_fmt_format_method__closure_f.Format")
	txt := flow_fmt_format_method__closure_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__closure_text(v int) string {rt.P("fixture.go:128:6 flow_fmt_format_method__closure_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__closure_view(s string) int {rt.P("fixture.go:132:6 flow_fmt_format_method__closure_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_format_method__closure() {rt.P("fixture.go:141:6 flow_fmt_format_method__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:143:11 func-lit")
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

func (t flow_fmt_format_method__iface_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:157:42 flow_fmt_format_method__iface_f.Format")
	txt := flow_fmt_format_method__iface_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__iface_text(v int) string {rt.P("fixture.go:163:6 flow_fmt_format_method__iface_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__iface_view(s string) int {rt.P("fixture.go:167:6 flow_fmt_format_method__iface_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:180:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__iface_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__iface_view(s)
	sink(r)
}

func flow_fmt_format_method__iface() {rt.P("fixture.go:190:6 flow_fmt_format_method__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_fmt_format_method__field_f struct{ n int }

func (t flow_fmt_format_method__field_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:198:42 flow_fmt_format_method__field_f.Format")
	txt := flow_fmt_format_method__field_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__field_text(v int) string {rt.P("fixture.go:204:6 flow_fmt_format_method__field_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__field_view(s string) int {rt.P("fixture.go:208:6 flow_fmt_format_method__field_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxBoxE struct{ f int }

func flow_fmt_format_method__field() {rt.P("fixture.go:219:6 flow_fmt_format_method__field")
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

func (t flow_fmt_format_method__elem_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:235:41 flow_fmt_format_method__elem_f.Format")
	txt := flow_fmt_format_method__elem_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__elem_text(v int) string {rt.P("fixture.go:241:6 flow_fmt_format_method__elem_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__elem_view(s string) int {rt.P("fixture.go:245:6 flow_fmt_format_method__elem_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func flow_fmt_format_method__elem() {rt.P("fixture.go:254:6 flow_fmt_format_method__elem")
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

func (t flow_fmt_format_method__ref_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:269:40 flow_fmt_format_method__ref_f.Format")
	txt := flow_fmt_format_method__ref_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__ref_text(v int) string {rt.P("fixture.go:275:6 flow_fmt_format_method__ref_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__ref_view(s string) int {rt.P("fixture.go:279:6 flow_fmt_format_method__ref_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:288:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_fmt_format_method__ref() {rt.P("fixture.go:292:6 flow_fmt_format_method__ref")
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

func (t ctrl_1__call_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:308:25 ctrl_1__call_f.Format")
	txt := ctrl_1__call_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__call_text(v int) string {rt.P("fixture.go:314:6 ctrl_1__call_text")
	return fmt.Sprint(v)
}

func ctrl_1__call_view(s string) int {rt.P("fixture.go:318:6 ctrl_1__call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:327:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__call_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__call_view(s)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:337:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_f struct{ n int }

func (t ctrl_1__generic_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:344:28 ctrl_1__generic_f.Format")
	txt := ctrl_1__generic_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__generic_text(v int) string {rt.P("fixture.go:350:6 ctrl_1__generic_text")
	return fmt.Sprint(v)
}

func ctrl_1__generic_view(s string) int {rt.P("fixture.go:354:6 ctrl_1__generic_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:363:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:368:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__generic_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__generic_view(s)
	sink(r)
}

type ctrl_1__file_f struct{ n int }

func (t ctrl_1__file_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:381:25 ctrl_1__file_f.Format")
	txt := ctrl_1__file_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__file_text(v int) string {rt.P("fixture.go:387:6 ctrl_1__file_text")
	return fmt.Sprint(v)
}

func ctrl_1__file_view(s string) int {rt.P("fixture.go:391:6 ctrl_1__file_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__file() {rt.P("fixture.go:400:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:405:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type ctrl_1__closure_f struct{ n int }

func (t ctrl_1__closure_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:412:28 ctrl_1__closure_f.Format")
	txt := ctrl_1__closure_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__closure_text(v int) string {rt.P("fixture.go:418:6 ctrl_1__closure_text")
	return fmt.Sprint(v)
}

func ctrl_1__closure_view(s string) int {rt.P("fixture.go:422:6 ctrl_1__closure_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:431:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:433:11 func-lit")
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

func (t ctrl_1__iface_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:447:26 ctrl_1__iface_f.Format")
	txt := ctrl_1__iface_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__iface_text(v int) string {rt.P("fixture.go:453:6 ctrl_1__iface_text")
	return fmt.Sprint(v)
}

func ctrl_1__iface_view(s string) int {rt.P("fixture.go:457:6 ctrl_1__iface_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:470:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__iface_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__iface_view(s)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:480:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_f struct{ n int }

func (t ctrl_1__field_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:488:26 ctrl_1__field_f.Format")
	txt := ctrl_1__field_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__field_text(v int) string {rt.P("fixture.go:494:6 ctrl_1__field_text")
	return fmt.Sprint(v)
}

func ctrl_1__field_view(s string) int {rt.P("fixture.go:498:6 ctrl_1__field_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:509:6 ctrl_1__field")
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

func (t ctrl_1__elem_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:525:25 ctrl_1__elem_f.Format")
	txt := ctrl_1__elem_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__elem_text(v int) string {rt.P("fixture.go:531:6 ctrl_1__elem_text")
	return fmt.Sprint(v)
}

func ctrl_1__elem_view(s string) int {rt.P("fixture.go:535:6 ctrl_1__elem_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctrl_1__elem() {rt.P("fixture.go:544:6 ctrl_1__elem")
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

func (t ctrl_1__ref_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:559:24 ctrl_1__ref_f.Format")
	txt := ctrl_1__ref_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__ref_text(v int) string {rt.P("fixture.go:565:6 ctrl_1__ref_text")
	return fmt.Sprint(v)
}

func ctrl_1__ref_view(s string) int {rt.P("fixture.go:569:6 ctrl_1__ref_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:578:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:582:6 ctrl_1__ref")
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
