package main

import (
	"errors"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/errors-unwrap/carrier"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_unwrap_method__call_n struct{ n int }

func (e flow_unwrap_method__call_n) Error() string {rt.P("fixture.go:18:37 flow_unwrap_method__call_n.Error")
	return "n"
}

type flow_unwrap_method__call_w struct{ inner error }

func (w flow_unwrap_method__call_w) Error() string {rt.P("fixture.go:24:37 flow_unwrap_method__call_w.Error")
	return "w"
}

func (w flow_unwrap_method__call_w) Unwrap() error {rt.P("fixture.go:28:37 flow_unwrap_method__call_w.Unwrap")
	return w.inner
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:32:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__call_n{n: x}
	w := flow_unwrap_method__call_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__call_n).n
	return r
}

func flow_unwrap_method__call() {rt.P("fixture.go:43:6 flow_unwrap_method__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flow_unwrap_method__generic_n struct{ n int }

func (e flow_unwrap_method__generic_n) Error() string {rt.P("fixture.go:51:40 flow_unwrap_method__generic_n.Error")
	return "n"
}

type flow_unwrap_method__generic_w struct{ inner error }

func (w flow_unwrap_method__generic_w) Error() string {rt.P("fixture.go:57:40 flow_unwrap_method__generic_w.Error")
	return "w"
}

func (w flow_unwrap_method__generic_w) Unwrap() error {rt.P("fixture.go:61:40 flow_unwrap_method__generic_w.Unwrap")
	return w.inner
}

func flow_unwrap_method__generic() {rt.P("fixture.go:65:6 flow_unwrap_method__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:71:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__generic_n{n: x}
	w := flow_unwrap_method__generic_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__generic_n).n
	return r
}

type flow_unwrap_method__file_n struct{ n int }

func (e flow_unwrap_method__file_n) Error() string {rt.P("fixture.go:85:37 flow_unwrap_method__file_n.Error")
	return "n"
}

type flow_unwrap_method__file_w struct{ inner error }

func (w flow_unwrap_method__file_w) Error() string {rt.P("fixture.go:91:37 flow_unwrap_method__file_w.Error")
	return "w"
}

func (w flow_unwrap_method__file_w) Unwrap() error {rt.P("fixture.go:95:37 flow_unwrap_method__file_w.Unwrap")
	return w.inner
}

func flow_unwrap_method__file() {rt.P("fixture.go:99:6 flow_unwrap_method__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_unwrap_method__pkg() {rt.P("fixture.go:105:6 flow_unwrap_method__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flow_unwrap_method__closure_n struct{ n int }

func (e flow_unwrap_method__closure_n) Error() string {rt.P("fixture.go:113:40 flow_unwrap_method__closure_n.Error")
	return "n"
}

type flow_unwrap_method__closure_w struct{ inner error }

func (w flow_unwrap_method__closure_w) Error() string {rt.P("fixture.go:119:40 flow_unwrap_method__closure_w.Error")
	return "w"
}

func (w flow_unwrap_method__closure_w) Unwrap() error {rt.P("fixture.go:123:40 flow_unwrap_method__closure_w.Unwrap")
	return w.inner
}

func flow_unwrap_method__closure() {rt.P("fixture.go:127:6 flow_unwrap_method__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:129:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var inner error = flow_unwrap_method__closure_n{n: x}
		w := flow_unwrap_method__closure_w{inner: inner}
		got := errors.Unwrap(w)
		r := got.(flow_unwrap_method__closure_n).n
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flow_unwrap_method__iface_n struct{ n int }

func (e flow_unwrap_method__iface_n) Error() string {rt.P("fixture.go:145:38 flow_unwrap_method__iface_n.Error")
	return "n"
}

type flow_unwrap_method__iface_w struct{ inner error }

func (w flow_unwrap_method__iface_w) Error() string {rt.P("fixture.go:151:38 flow_unwrap_method__iface_w.Error")
	return "w"
}

func (w flow_unwrap_method__iface_w) Unwrap() error {rt.P("fixture.go:155:38 flow_unwrap_method__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:163:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__iface_n{n: x}
	w := flow_unwrap_method__iface_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__iface_n).n
	return r
}

func flow_unwrap_method__iface() {rt.P("fixture.go:174:6 flow_unwrap_method__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_unwrap_method__field_n struct{ n int }

func (e flow_unwrap_method__field_n) Error() string {rt.P("fixture.go:183:38 flow_unwrap_method__field_n.Error")
	return "n"
}

type flow_unwrap_method__field_w struct{ inner error }

func (w flow_unwrap_method__field_w) Error() string {rt.P("fixture.go:189:38 flow_unwrap_method__field_w.Error")
	return "w"
}

func (w flow_unwrap_method__field_w) Unwrap() error {rt.P("fixture.go:193:38 flow_unwrap_method__field_w.Unwrap")
	return w.inner
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:199:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__field_n{n: x}
	w := flow_unwrap_method__field_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__field_n).n
	ctxB.f = r
}

func flow_unwrap_method__field() {rt.P("fixture.go:210:6 flow_unwrap_method__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_unwrap_method__elem_n struct{ n int }

func (e flow_unwrap_method__elem_n) Error() string {rt.P("fixture.go:220:37 flow_unwrap_method__elem_n.Error")
	return "n"
}

type flow_unwrap_method__elem_w struct{ inner error }

func (w flow_unwrap_method__elem_w) Error() string {rt.P("fixture.go:226:37 flow_unwrap_method__elem_w.Error")
	return "w"
}

func (w flow_unwrap_method__elem_w) Unwrap() error {rt.P("fixture.go:230:37 flow_unwrap_method__elem_w.Unwrap")
	return w.inner
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:234:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__elem_n{n: x}
	w := flow_unwrap_method__elem_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__elem_n).n
	return []int{r}
}

func flow_unwrap_method__elem() {rt.P("fixture.go:245:6 flow_unwrap_method__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_unwrap_method__ref_n struct{ n int }

func (e flow_unwrap_method__ref_n) Error() string {rt.P("fixture.go:254:36 flow_unwrap_method__ref_n.Error")
	return "n"
}

type flow_unwrap_method__ref_w struct{ inner error }

func (w flow_unwrap_method__ref_w) Error() string {rt.P("fixture.go:260:36 flow_unwrap_method__ref_w.Error")
	return "w"
}

func (w flow_unwrap_method__ref_w) Unwrap() error {rt.P("fixture.go:264:36 flow_unwrap_method__ref_w.Unwrap")
	return w.inner
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:268:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__ref_n{n: x}
	w := flow_unwrap_method__ref_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__ref_n).n
	*ctxO = r
}

func flow_unwrap_method__ref() {rt.P("fixture.go:279:6 flow_unwrap_method__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_n struct{ n int }

func (e ctrl_1__call_n) Error() string {rt.P("fixture.go:289:25 ctrl_1__call_n.Error")
	return "n"
}

type ctrl_1__call_w struct{ inner error }

func (w ctrl_1__call_w) Error() string {rt.P("fixture.go:295:25 ctrl_1__call_w.Error")
	return "w"
}

func (w ctrl_1__call_w) Unwrap() error {rt.P("fixture.go:299:25 ctrl_1__call_w.Unwrap")
	return w.inner
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:303:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__call_n{n: x}
	w := ctrl_1__call_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__call_n).n
	return r
}

func ctrl_1__call() {rt.P("fixture.go:314:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_n struct{ n int }

func (e ctrl_1__generic_n) Error() string {rt.P("fixture.go:322:28 ctrl_1__generic_n.Error")
	return "n"
}

type ctrl_1__generic_w struct{ inner error }

func (w ctrl_1__generic_w) Error() string {rt.P("fixture.go:328:28 ctrl_1__generic_w.Error")
	return "w"
}

func (w ctrl_1__generic_w) Unwrap() error {rt.P("fixture.go:332:28 ctrl_1__generic_w.Unwrap")
	return w.inner
}

func ctrl_1__generic() {rt.P("fixture.go:336:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:342:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__generic_n{n: x}
	w := ctrl_1__generic_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__generic_n).n
	return r
}

type ctrl_1__file_n struct{ n int }

func (e ctrl_1__file_n) Error() string {rt.P("fixture.go:356:25 ctrl_1__file_n.Error")
	return "n"
}

type ctrl_1__file_w struct{ inner error }

func (w ctrl_1__file_w) Error() string {rt.P("fixture.go:362:25 ctrl_1__file_w.Error")
	return "w"
}

func (w ctrl_1__file_w) Unwrap() error {rt.P("fixture.go:366:25 ctrl_1__file_w.Unwrap")
	return w.inner
}

func ctrl_1__file() {rt.P("fixture.go:370:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:376:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type ctrl_1__closure_n struct{ n int }

func (e ctrl_1__closure_n) Error() string {rt.P("fixture.go:384:28 ctrl_1__closure_n.Error")
	return "n"
}

type ctrl_1__closure_w struct{ inner error }

func (w ctrl_1__closure_w) Error() string {rt.P("fixture.go:390:28 ctrl_1__closure_w.Error")
	return "w"
}

func (w ctrl_1__closure_w) Unwrap() error {rt.P("fixture.go:394:28 ctrl_1__closure_w.Unwrap")
	return w.inner
}

func ctrl_1__closure() {rt.P("fixture.go:398:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:400:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var inner error = ctrl_1__closure_n{n: x}
		w := ctrl_1__closure_w{inner: inner}
		got := errors.Unwrap(w)
		r := got.(ctrl_1__closure_n).n
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctrl_1__iface_n struct{ n int }

func (e ctrl_1__iface_n) Error() string {rt.P("fixture.go:416:26 ctrl_1__iface_n.Error")
	return "n"
}

type ctrl_1__iface_w struct{ inner error }

func (w ctrl_1__iface_w) Error() string {rt.P("fixture.go:422:26 ctrl_1__iface_w.Error")
	return "w"
}

func (w ctrl_1__iface_w) Unwrap() error {rt.P("fixture.go:426:26 ctrl_1__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:434:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__iface_n{n: x}
	w := ctrl_1__iface_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__iface_n).n
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:445:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_n struct{ n int }

func (e ctrl_1__field_n) Error() string {rt.P("fixture.go:454:26 ctrl_1__field_n.Error")
	return "n"
}

type ctrl_1__field_w struct{ inner error }

func (w ctrl_1__field_w) Error() string {rt.P("fixture.go:460:26 ctrl_1__field_w.Error")
	return "w"
}

func (w ctrl_1__field_w) Unwrap() error {rt.P("fixture.go:464:26 ctrl_1__field_w.Unwrap")
	return w.inner
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:470:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__field_n{n: x}
	w := ctrl_1__field_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__field_n).n
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:481:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_n struct{ n int }

func (e ctrl_1__elem_n) Error() string {rt.P("fixture.go:491:25 ctrl_1__elem_n.Error")
	return "n"
}

type ctrl_1__elem_w struct{ inner error }

func (w ctrl_1__elem_w) Error() string {rt.P("fixture.go:497:25 ctrl_1__elem_w.Error")
	return "w"
}

func (w ctrl_1__elem_w) Unwrap() error {rt.P("fixture.go:501:25 ctrl_1__elem_w.Unwrap")
	return w.inner
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:505:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__elem_n{n: x}
	w := ctrl_1__elem_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__elem_n).n
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:516:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_n struct{ n int }

func (e ctrl_1__ref_n) Error() string {rt.P("fixture.go:525:24 ctrl_1__ref_n.Error")
	return "n"
}

type ctrl_1__ref_w struct{ inner error }

func (w ctrl_1__ref_w) Error() string {rt.P("fixture.go:531:24 ctrl_1__ref_w.Error")
	return "w"
}

func (w ctrl_1__ref_w) Unwrap() error {rt.P("fixture.go:535:24 ctrl_1__ref_w.Unwrap")
	return w.inner
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:539:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__ref_n{n: x}
	w := ctrl_1__ref_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__ref_n).n
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:550:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_unwrap_method__call": flow_unwrap_method__call,
	"flow_unwrap_method__generic": flow_unwrap_method__generic,
	"flow_unwrap_method__file": flow_unwrap_method__file,
	"flow_unwrap_method__pkg": flow_unwrap_method__pkg,
	"flow_unwrap_method__closure": flow_unwrap_method__closure,
	"flow_unwrap_method__iface": flow_unwrap_method__iface,
	"flow_unwrap_method__field": flow_unwrap_method__field,
	"flow_unwrap_method__elem": flow_unwrap_method__elem,
	"flow_unwrap_method__ref": flow_unwrap_method__ref,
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
