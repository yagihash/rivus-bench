package main

import (
	"errors"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/errors-unwrap/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:32:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__call_n{n: x}
	w := flow_unwrap_method__call_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__call_n).n
	sink(r)
}

func flow_unwrap_method__call() {rt.P("fixture.go:43:6 flow_unwrap_method__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flow_unwrap_method__generic_n struct{ n int }

func (e flow_unwrap_method__generic_n) Error() string {rt.P("fixture.go:50:40 flow_unwrap_method__generic_n.Error")
	return "n"
}

type flow_unwrap_method__generic_w struct{ inner error }

func (w flow_unwrap_method__generic_w) Error() string {rt.P("fixture.go:56:40 flow_unwrap_method__generic_w.Error")
	return "w"
}

func (w flow_unwrap_method__generic_w) Unwrap() error {rt.P("fixture.go:60:40 flow_unwrap_method__generic_w.Unwrap")
	return w.inner
}

func flow_unwrap_method__generic() {rt.P("fixture.go:64:6 flow_unwrap_method__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:69:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__generic_n{n: x}
	w := flow_unwrap_method__generic_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__generic_n).n
	sink(r)
}

type flow_unwrap_method__file_n struct{ n int }

func (e flow_unwrap_method__file_n) Error() string {rt.P("fixture.go:83:37 flow_unwrap_method__file_n.Error")
	return "n"
}

type flow_unwrap_method__file_w struct{ inner error }

func (w flow_unwrap_method__file_w) Error() string {rt.P("fixture.go:89:37 flow_unwrap_method__file_w.Error")
	return "w"
}

func (w flow_unwrap_method__file_w) Unwrap() error {rt.P("fixture.go:93:37 flow_unwrap_method__file_w.Unwrap")
	return w.inner
}

func flow_unwrap_method__file() {rt.P("fixture.go:97:6 flow_unwrap_method__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_unwrap_method__pkg() {rt.P("fixture.go:102:6 flow_unwrap_method__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flow_unwrap_method__closure_n struct{ n int }

func (e flow_unwrap_method__closure_n) Error() string {rt.P("fixture.go:109:40 flow_unwrap_method__closure_n.Error")
	return "n"
}

type flow_unwrap_method__closure_w struct{ inner error }

func (w flow_unwrap_method__closure_w) Error() string {rt.P("fixture.go:115:40 flow_unwrap_method__closure_w.Error")
	return "w"
}

func (w flow_unwrap_method__closure_w) Unwrap() error {rt.P("fixture.go:119:40 flow_unwrap_method__closure_w.Unwrap")
	return w.inner
}

func flow_unwrap_method__closure() {rt.P("fixture.go:123:6 flow_unwrap_method__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:125:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var inner error = flow_unwrap_method__closure_n{n: x}
		w := flow_unwrap_method__closure_w{inner: inner}
		got := errors.Unwrap(w)
		r := got.(flow_unwrap_method__closure_n).n
		sink(r)
	}
	ctxCl()
}

type flow_unwrap_method__iface_n struct{ n int }

func (e flow_unwrap_method__iface_n) Error() string {rt.P("fixture.go:140:38 flow_unwrap_method__iface_n.Error")
	return "n"
}

type flow_unwrap_method__iface_w struct{ inner error }

func (w flow_unwrap_method__iface_w) Error() string {rt.P("fixture.go:146:38 flow_unwrap_method__iface_w.Error")
	return "w"
}

func (w flow_unwrap_method__iface_w) Unwrap() error {rt.P("fixture.go:150:38 flow_unwrap_method__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:158:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__iface_n{n: x}
	w := flow_unwrap_method__iface_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__iface_n).n
	sink(r)
}

func flow_unwrap_method__iface() {rt.P("fixture.go:169:6 flow_unwrap_method__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_unwrap_method__field_n struct{ n int }

func (e flow_unwrap_method__field_n) Error() string {rt.P("fixture.go:177:38 flow_unwrap_method__field_n.Error")
	return "n"
}

type flow_unwrap_method__field_w struct{ inner error }

func (w flow_unwrap_method__field_w) Error() string {rt.P("fixture.go:183:38 flow_unwrap_method__field_w.Error")
	return "w"
}

func (w flow_unwrap_method__field_w) Unwrap() error {rt.P("fixture.go:187:38 flow_unwrap_method__field_w.Unwrap")
	return w.inner
}

type ctxBoxE struct{ f int }

func flow_unwrap_method__field() {rt.P("fixture.go:193:6 flow_unwrap_method__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__field_n{n: x}
	w := flow_unwrap_method__field_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__field_n).n
	sink(r)
}

type flow_unwrap_method__elem_n struct{ n int }

func (e flow_unwrap_method__elem_n) Error() string {rt.P("fixture.go:210:37 flow_unwrap_method__elem_n.Error")
	return "n"
}

type flow_unwrap_method__elem_w struct{ inner error }

func (w flow_unwrap_method__elem_w) Error() string {rt.P("fixture.go:216:37 flow_unwrap_method__elem_w.Error")
	return "w"
}

func (w flow_unwrap_method__elem_w) Unwrap() error {rt.P("fixture.go:220:37 flow_unwrap_method__elem_w.Unwrap")
	return w.inner
}

func flow_unwrap_method__elem() {rt.P("fixture.go:224:6 flow_unwrap_method__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__elem_n{n: x}
	w := flow_unwrap_method__elem_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__elem_n).n
	sink(r)
}

type flow_unwrap_method__ref_n struct{ n int }

func (e flow_unwrap_method__ref_n) Error() string {rt.P("fixture.go:240:36 flow_unwrap_method__ref_n.Error")
	return "n"
}

type flow_unwrap_method__ref_w struct{ inner error }

func (w flow_unwrap_method__ref_w) Error() string {rt.P("fixture.go:246:36 flow_unwrap_method__ref_w.Error")
	return "w"
}

func (w flow_unwrap_method__ref_w) Unwrap() error {rt.P("fixture.go:250:36 flow_unwrap_method__ref_w.Unwrap")
	return w.inner
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:254:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_unwrap_method__ref() {rt.P("fixture.go:258:6 flow_unwrap_method__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__ref_n{n: x}
	w := flow_unwrap_method__ref_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__ref_n).n
	sink(r)
}

type ctrl_1__call_n struct{ n int }

func (e ctrl_1__call_n) Error() string {rt.P("fixture.go:275:25 ctrl_1__call_n.Error")
	return "n"
}

type ctrl_1__call_w struct{ inner error }

func (w ctrl_1__call_w) Error() string {rt.P("fixture.go:281:25 ctrl_1__call_w.Error")
	return "w"
}

func (w ctrl_1__call_w) Unwrap() error {rt.P("fixture.go:285:25 ctrl_1__call_w.Unwrap")
	return w.inner
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:289:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__call_n{n: x}
	w := ctrl_1__call_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__call_n).n
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:300:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_n struct{ n int }

func (e ctrl_1__generic_n) Error() string {rt.P("fixture.go:307:28 ctrl_1__generic_n.Error")
	return "n"
}

type ctrl_1__generic_w struct{ inner error }

func (w ctrl_1__generic_w) Error() string {rt.P("fixture.go:313:28 ctrl_1__generic_w.Error")
	return "w"
}

func (w ctrl_1__generic_w) Unwrap() error {rt.P("fixture.go:317:28 ctrl_1__generic_w.Unwrap")
	return w.inner
}

func ctrl_1__generic() {rt.P("fixture.go:321:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:326:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__generic_n{n: x}
	w := ctrl_1__generic_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__generic_n).n
	sink(r)
}

type ctrl_1__file_n struct{ n int }

func (e ctrl_1__file_n) Error() string {rt.P("fixture.go:340:25 ctrl_1__file_n.Error")
	return "n"
}

type ctrl_1__file_w struct{ inner error }

func (w ctrl_1__file_w) Error() string {rt.P("fixture.go:346:25 ctrl_1__file_w.Error")
	return "w"
}

func (w ctrl_1__file_w) Unwrap() error {rt.P("fixture.go:350:25 ctrl_1__file_w.Unwrap")
	return w.inner
}

func ctrl_1__file() {rt.P("fixture.go:354:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:359:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type ctrl_1__closure_n struct{ n int }

func (e ctrl_1__closure_n) Error() string {rt.P("fixture.go:366:28 ctrl_1__closure_n.Error")
	return "n"
}

type ctrl_1__closure_w struct{ inner error }

func (w ctrl_1__closure_w) Error() string {rt.P("fixture.go:372:28 ctrl_1__closure_w.Error")
	return "w"
}

func (w ctrl_1__closure_w) Unwrap() error {rt.P("fixture.go:376:28 ctrl_1__closure_w.Unwrap")
	return w.inner
}

func ctrl_1__closure() {rt.P("fixture.go:380:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:382:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var inner error = ctrl_1__closure_n{n: x}
		w := ctrl_1__closure_w{inner: inner}
		got := errors.Unwrap(w)
		r := got.(ctrl_1__closure_n).n
		sink(r)
	}
	ctxCl()
}

type ctrl_1__iface_n struct{ n int }

func (e ctrl_1__iface_n) Error() string {rt.P("fixture.go:397:26 ctrl_1__iface_n.Error")
	return "n"
}

type ctrl_1__iface_w struct{ inner error }

func (w ctrl_1__iface_w) Error() string {rt.P("fixture.go:403:26 ctrl_1__iface_w.Error")
	return "w"
}

func (w ctrl_1__iface_w) Unwrap() error {rt.P("fixture.go:407:26 ctrl_1__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:415:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__iface_n{n: x}
	w := ctrl_1__iface_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__iface_n).n
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:426:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_n struct{ n int }

func (e ctrl_1__field_n) Error() string {rt.P("fixture.go:434:26 ctrl_1__field_n.Error")
	return "n"
}

type ctrl_1__field_w struct{ inner error }

func (w ctrl_1__field_w) Error() string {rt.P("fixture.go:440:26 ctrl_1__field_w.Error")
	return "w"
}

func (w ctrl_1__field_w) Unwrap() error {rt.P("fixture.go:444:26 ctrl_1__field_w.Unwrap")
	return w.inner
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:450:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__field_n{n: x}
	w := ctrl_1__field_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__field_n).n
	sink(r)
}

type ctrl_1__elem_n struct{ n int }

func (e ctrl_1__elem_n) Error() string {rt.P("fixture.go:467:25 ctrl_1__elem_n.Error")
	return "n"
}

type ctrl_1__elem_w struct{ inner error }

func (w ctrl_1__elem_w) Error() string {rt.P("fixture.go:473:25 ctrl_1__elem_w.Error")
	return "w"
}

func (w ctrl_1__elem_w) Unwrap() error {rt.P("fixture.go:477:25 ctrl_1__elem_w.Unwrap")
	return w.inner
}

func ctrl_1__elem() {rt.P("fixture.go:481:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__elem_n{n: x}
	w := ctrl_1__elem_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__elem_n).n
	sink(r)
}

type ctrl_1__ref_n struct{ n int }

func (e ctrl_1__ref_n) Error() string {rt.P("fixture.go:497:24 ctrl_1__ref_n.Error")
	return "n"
}

type ctrl_1__ref_w struct{ inner error }

func (w ctrl_1__ref_w) Error() string {rt.P("fixture.go:503:24 ctrl_1__ref_w.Error")
	return "w"
}

func (w ctrl_1__ref_w) Unwrap() error {rt.P("fixture.go:507:24 ctrl_1__ref_w.Unwrap")
	return w.inner
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:511:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:515:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__ref_n{n: x}
	w := ctrl_1__ref_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__ref_n).n
	sink(r)
}

type flow_unwrap_method_string__call_n struct{ n string }

func (e flow_unwrap_method_string__call_n) Error() string {rt.P("fixture.go:532:44 flow_unwrap_method_string__call_n.Error")
	return "n"
}

type flow_unwrap_method_string__call_w struct{ inner error }

func (w flow_unwrap_method_string__call_w) Error() string {rt.P("fixture.go:538:44 flow_unwrap_method_string__call_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__call_w) Unwrap() error {rt.P("fixture.go:542:44 flow_unwrap_method_string__call_w.Unwrap")
	return w.inner
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:546:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string__call_n{n: x}
	w := flow_unwrap_method_string__call_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string__call_n).n
	sinkString(r)
}

func flow_unwrap_method_string__call() {rt.P("fixture.go:557:6 flow_unwrap_method_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

type flow_unwrap_method_string__generic_n struct{ n string }

func (e flow_unwrap_method_string__generic_n) Error() string {rt.P("fixture.go:564:47 flow_unwrap_method_string__generic_n.Error")
	return "n"
}

type flow_unwrap_method_string__generic_w struct{ inner error }

func (w flow_unwrap_method_string__generic_w) Error() string {rt.P("fixture.go:570:47 flow_unwrap_method_string__generic_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__generic_w) Unwrap() error {rt.P("fixture.go:574:47 flow_unwrap_method_string__generic_w.Unwrap")
	return w.inner
}

func flow_unwrap_method_string__generic() {rt.P("fixture.go:578:6 flow_unwrap_method_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:583:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string__generic_n{n: x}
	w := flow_unwrap_method_string__generic_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string__generic_n).n
	sinkString(r)
}

type flow_unwrap_method_string__file_n struct{ n string }

func (e flow_unwrap_method_string__file_n) Error() string {rt.P("fixture.go:597:44 flow_unwrap_method_string__file_n.Error")
	return "n"
}

type flow_unwrap_method_string__file_w struct{ inner error }

func (w flow_unwrap_method_string__file_w) Error() string {rt.P("fixture.go:603:44 flow_unwrap_method_string__file_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__file_w) Unwrap() error {rt.P("fixture.go:607:44 flow_unwrap_method_string__file_w.Unwrap")
	return w.inner
}

func flow_unwrap_method_string__file() {rt.P("fixture.go:611:6 flow_unwrap_method_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_unwrap_method_string__pkg() {rt.P("fixture.go:616:6 flow_unwrap_method_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

type flow_unwrap_method_string__closure_n struct{ n string }

func (e flow_unwrap_method_string__closure_n) Error() string {rt.P("fixture.go:623:47 flow_unwrap_method_string__closure_n.Error")
	return "n"
}

type flow_unwrap_method_string__closure_w struct{ inner error }

func (w flow_unwrap_method_string__closure_w) Error() string {rt.P("fixture.go:629:47 flow_unwrap_method_string__closure_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__closure_w) Unwrap() error {rt.P("fixture.go:633:47 flow_unwrap_method_string__closure_w.Unwrap")
	return w.inner
}

func flow_unwrap_method_string__closure() {rt.P("fixture.go:637:6 flow_unwrap_method_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:639:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		var inner error = flow_unwrap_method_string__closure_n{n: x}
		w := flow_unwrap_method_string__closure_w{inner: inner}
		got := errors.Unwrap(w)
		r := got.(flow_unwrap_method_string__closure_n).n
		sinkString(r)
	}
	ctxCl()
}

type flow_unwrap_method_string__iface_n struct{ n string }

func (e flow_unwrap_method_string__iface_n) Error() string {rt.P("fixture.go:654:45 flow_unwrap_method_string__iface_n.Error")
	return "n"
}

type flow_unwrap_method_string__iface_w struct{ inner error }

func (w flow_unwrap_method_string__iface_w) Error() string {rt.P("fixture.go:660:45 flow_unwrap_method_string__iface_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__iface_w) Unwrap() error {rt.P("fixture.go:664:45 flow_unwrap_method_string__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:672:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string__iface_n{n: x}
	w := flow_unwrap_method_string__iface_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string__iface_n).n
	sinkString(r)
}

func flow_unwrap_method_string__iface() {rt.P("fixture.go:683:6 flow_unwrap_method_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type flow_unwrap_method_string__field_n struct{ n string }

func (e flow_unwrap_method_string__field_n) Error() string {rt.P("fixture.go:691:45 flow_unwrap_method_string__field_n.Error")
	return "n"
}

type flow_unwrap_method_string__field_w struct{ inner error }

func (w flow_unwrap_method_string__field_w) Error() string {rt.P("fixture.go:697:45 flow_unwrap_method_string__field_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__field_w) Unwrap() error {rt.P("fixture.go:701:45 flow_unwrap_method_string__field_w.Unwrap")
	return w.inner
}

type ctxBoxSE struct{ f string }

func flow_unwrap_method_string__field() {rt.P("fixture.go:707:6 flow_unwrap_method_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string__field_n{n: x}
	w := flow_unwrap_method_string__field_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string__field_n).n
	sinkString(r)
}

type flow_unwrap_method_string__elem_n struct{ n string }

func (e flow_unwrap_method_string__elem_n) Error() string {rt.P("fixture.go:724:44 flow_unwrap_method_string__elem_n.Error")
	return "n"
}

type flow_unwrap_method_string__elem_w struct{ inner error }

func (w flow_unwrap_method_string__elem_w) Error() string {rt.P("fixture.go:730:44 flow_unwrap_method_string__elem_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__elem_w) Unwrap() error {rt.P("fixture.go:734:44 flow_unwrap_method_string__elem_w.Unwrap")
	return w.inner
}

func flow_unwrap_method_string__elem() {rt.P("fixture.go:738:6 flow_unwrap_method_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string__elem_n{n: x}
	w := flow_unwrap_method_string__elem_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string__elem_n).n
	sinkString(r)
}

type flow_unwrap_method_string__ref_n struct{ n string }

func (e flow_unwrap_method_string__ref_n) Error() string {rt.P("fixture.go:754:43 flow_unwrap_method_string__ref_n.Error")
	return "n"
}

type flow_unwrap_method_string__ref_w struct{ inner error }

func (w flow_unwrap_method_string__ref_w) Error() string {rt.P("fixture.go:760:43 flow_unwrap_method_string__ref_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__ref_w) Unwrap() error {rt.P("fixture.go:764:43 flow_unwrap_method_string__ref_w.Unwrap")
	return w.inner
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:768:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_unwrap_method_string__ref() {rt.P("fixture.go:772:6 flow_unwrap_method_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string__ref_n{n: x}
	w := flow_unwrap_method_string__ref_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string__ref_n).n
	sinkString(r)
}

type ctrl_2__call_n struct{ n string }

func (e ctrl_2__call_n) Error() string {rt.P("fixture.go:789:25 ctrl_2__call_n.Error")
	return "n"
}

type ctrl_2__call_w struct{ inner error }

func (w ctrl_2__call_w) Error() string {rt.P("fixture.go:795:25 ctrl_2__call_w.Error")
	return "w"
}

func (w ctrl_2__call_w) Unwrap() error {rt.P("fixture.go:799:25 ctrl_2__call_w.Unwrap")
	return w.inner
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:803:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__call_n{n: x}
	w := ctrl_2__call_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_2__call_n).n
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:814:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

type ctrl_2__generic_n struct{ n string }

func (e ctrl_2__generic_n) Error() string {rt.P("fixture.go:821:28 ctrl_2__generic_n.Error")
	return "n"
}

type ctrl_2__generic_w struct{ inner error }

func (w ctrl_2__generic_w) Error() string {rt.P("fixture.go:827:28 ctrl_2__generic_w.Error")
	return "w"
}

func (w ctrl_2__generic_w) Unwrap() error {rt.P("fixture.go:831:28 ctrl_2__generic_w.Unwrap")
	return w.inner
}

func ctrl_2__generic() {rt.P("fixture.go:835:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:840:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__generic_n{n: x}
	w := ctrl_2__generic_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_2__generic_n).n
	sinkString(r)
}

type ctrl_2__file_n struct{ n string }

func (e ctrl_2__file_n) Error() string {rt.P("fixture.go:854:25 ctrl_2__file_n.Error")
	return "n"
}

type ctrl_2__file_w struct{ inner error }

func (w ctrl_2__file_w) Error() string {rt.P("fixture.go:860:25 ctrl_2__file_w.Error")
	return "w"
}

func (w ctrl_2__file_w) Unwrap() error {rt.P("fixture.go:864:25 ctrl_2__file_w.Unwrap")
	return w.inner
}

func ctrl_2__file() {rt.P("fixture.go:868:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:873:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

type ctrl_2__closure_n struct{ n string }

func (e ctrl_2__closure_n) Error() string {rt.P("fixture.go:880:28 ctrl_2__closure_n.Error")
	return "n"
}

type ctrl_2__closure_w struct{ inner error }

func (w ctrl_2__closure_w) Error() string {rt.P("fixture.go:886:28 ctrl_2__closure_w.Error")
	return "w"
}

func (w ctrl_2__closure_w) Unwrap() error {rt.P("fixture.go:890:28 ctrl_2__closure_w.Unwrap")
	return w.inner
}

func ctrl_2__closure() {rt.P("fixture.go:894:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:896:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		var inner error = ctrl_2__closure_n{n: x}
		w := ctrl_2__closure_w{inner: inner}
		got := errors.Unwrap(w)
		r := got.(ctrl_2__closure_n).n
		sinkString(r)
	}
	ctxCl()
}

type ctrl_2__iface_n struct{ n string }

func (e ctrl_2__iface_n) Error() string {rt.P("fixture.go:911:26 ctrl_2__iface_n.Error")
	return "n"
}

type ctrl_2__iface_w struct{ inner error }

func (w ctrl_2__iface_w) Error() string {rt.P("fixture.go:917:26 ctrl_2__iface_w.Error")
	return "w"
}

func (w ctrl_2__iface_w) Unwrap() error {rt.P("fixture.go:921:26 ctrl_2__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:929:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__iface_n{n: x}
	w := ctrl_2__iface_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_2__iface_n).n
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:940:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctrl_2__field_n struct{ n string }

func (e ctrl_2__field_n) Error() string {rt.P("fixture.go:948:26 ctrl_2__field_n.Error")
	return "n"
}

type ctrl_2__field_w struct{ inner error }

func (w ctrl_2__field_w) Error() string {rt.P("fixture.go:954:26 ctrl_2__field_w.Error")
	return "w"
}

func (w ctrl_2__field_w) Unwrap() error {rt.P("fixture.go:958:26 ctrl_2__field_w.Unwrap")
	return w.inner
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:964:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__field_n{n: x}
	w := ctrl_2__field_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_2__field_n).n
	sinkString(r)
}

type ctrl_2__elem_n struct{ n string }

func (e ctrl_2__elem_n) Error() string {rt.P("fixture.go:981:25 ctrl_2__elem_n.Error")
	return "n"
}

type ctrl_2__elem_w struct{ inner error }

func (w ctrl_2__elem_w) Error() string {rt.P("fixture.go:987:25 ctrl_2__elem_w.Error")
	return "w"
}

func (w ctrl_2__elem_w) Unwrap() error {rt.P("fixture.go:991:25 ctrl_2__elem_w.Unwrap")
	return w.inner
}

func ctrl_2__elem() {rt.P("fixture.go:995:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__elem_n{n: x}
	w := ctrl_2__elem_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_2__elem_n).n
	sinkString(r)
}

type ctrl_2__ref_n struct{ n string }

func (e ctrl_2__ref_n) Error() string {rt.P("fixture.go:1011:24 ctrl_2__ref_n.Error")
	return "n"
}

type ctrl_2__ref_w struct{ inner error }

func (w ctrl_2__ref_w) Error() string {rt.P("fixture.go:1017:24 ctrl_2__ref_w.Error")
	return "w"
}

func (w ctrl_2__ref_w) Unwrap() error {rt.P("fixture.go:1021:24 ctrl_2__ref_w.Unwrap")
	return w.inner
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:1025:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:1029:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__ref_n{n: x}
	w := ctrl_2__ref_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_2__ref_n).n
	sinkString(r)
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
	"flow_unwrap_method_string__call": flow_unwrap_method_string__call,
	"flow_unwrap_method_string__generic": flow_unwrap_method_string__generic,
	"flow_unwrap_method_string__file": flow_unwrap_method_string__file,
	"flow_unwrap_method_string__pkg": flow_unwrap_method_string__pkg,
	"flow_unwrap_method_string__closure": flow_unwrap_method_string__closure,
	"flow_unwrap_method_string__iface": flow_unwrap_method_string__iface,
	"flow_unwrap_method_string__field": flow_unwrap_method_string__field,
	"flow_unwrap_method_string__elem": flow_unwrap_method_string__elem,
	"flow_unwrap_method_string__ref": flow_unwrap_method_string__ref,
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
