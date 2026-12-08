package main

import (
	"errors"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/errors-as/carrier"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_as_chain__call_n struct{ n int }

func (e flow_as_chain__call_n) Error() string {rt.P("fixture.go:18:32 flow_as_chain__call_n.Error")
	return "n"
}

type flow_as_chain__call_w struct{ inner error }

func (w flow_as_chain__call_w) Error() string {rt.P("fixture.go:24:32 flow_as_chain__call_w.Error")
	return "w"
}

func (w flow_as_chain__call_w) Unwrap() error {rt.P("fixture.go:28:32 flow_as_chain__call_w.Unwrap")
	return w.inner
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:32:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__call_n{n: x}
	w := flow_as_chain__call_w{inner: inner}
	var target flow_as_chain__call_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

func flow_as_chain__call() {rt.P("fixture.go:45:6 flow_as_chain__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flow_as_chain__generic_n struct{ n int }

func (e flow_as_chain__generic_n) Error() string {rt.P("fixture.go:52:35 flow_as_chain__generic_n.Error")
	return "n"
}

type flow_as_chain__generic_w struct{ inner error }

func (w flow_as_chain__generic_w) Error() string {rt.P("fixture.go:58:35 flow_as_chain__generic_w.Error")
	return "w"
}

func (w flow_as_chain__generic_w) Unwrap() error {rt.P("fixture.go:62:35 flow_as_chain__generic_w.Unwrap")
	return w.inner
}

func flow_as_chain__generic() {rt.P("fixture.go:66:6 flow_as_chain__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:71:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__generic_n{n: x}
	w := flow_as_chain__generic_w{inner: inner}
	var target flow_as_chain__generic_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

type flow_as_chain__file_n struct{ n int }

func (e flow_as_chain__file_n) Error() string {rt.P("fixture.go:87:32 flow_as_chain__file_n.Error")
	return "n"
}

type flow_as_chain__file_w struct{ inner error }

func (w flow_as_chain__file_w) Error() string {rt.P("fixture.go:93:32 flow_as_chain__file_w.Error")
	return "w"
}

func (w flow_as_chain__file_w) Unwrap() error {rt.P("fixture.go:97:32 flow_as_chain__file_w.Unwrap")
	return w.inner
}

func flow_as_chain__file() {rt.P("fixture.go:101:6 flow_as_chain__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_as_chain__pkg() {rt.P("fixture.go:106:6 flow_as_chain__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flow_as_chain__closure_n struct{ n int }

func (e flow_as_chain__closure_n) Error() string {rt.P("fixture.go:113:35 flow_as_chain__closure_n.Error")
	return "n"
}

type flow_as_chain__closure_w struct{ inner error }

func (w flow_as_chain__closure_w) Error() string {rt.P("fixture.go:119:35 flow_as_chain__closure_w.Error")
	return "w"
}

func (w flow_as_chain__closure_w) Unwrap() error {rt.P("fixture.go:123:35 flow_as_chain__closure_w.Unwrap")
	return w.inner
}

func flow_as_chain__closure() {rt.P("fixture.go:127:6 flow_as_chain__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:129:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var inner error = flow_as_chain__closure_n{n: x}
		w := flow_as_chain__closure_w{inner: inner}
		var target flow_as_chain__closure_n
		ok := errors.As(w, &target)
		_ = ok
		r := target.n
		sink(r)
	}
	ctxCl()
}

type flow_as_chain__iface_n struct{ n int }

func (e flow_as_chain__iface_n) Error() string {rt.P("fixture.go:146:33 flow_as_chain__iface_n.Error")
	return "n"
}

type flow_as_chain__iface_w struct{ inner error }

func (w flow_as_chain__iface_w) Error() string {rt.P("fixture.go:152:33 flow_as_chain__iface_w.Error")
	return "w"
}

func (w flow_as_chain__iface_w) Unwrap() error {rt.P("fixture.go:156:33 flow_as_chain__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:164:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__iface_n{n: x}
	w := flow_as_chain__iface_w{inner: inner}
	var target flow_as_chain__iface_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

func flow_as_chain__iface() {rt.P("fixture.go:177:6 flow_as_chain__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_as_chain__field_n struct{ n int }

func (e flow_as_chain__field_n) Error() string {rt.P("fixture.go:185:33 flow_as_chain__field_n.Error")
	return "n"
}

type flow_as_chain__field_w struct{ inner error }

func (w flow_as_chain__field_w) Error() string {rt.P("fixture.go:191:33 flow_as_chain__field_w.Error")
	return "w"
}

func (w flow_as_chain__field_w) Unwrap() error {rt.P("fixture.go:195:33 flow_as_chain__field_w.Unwrap")
	return w.inner
}

type ctxBoxE struct{ f int }

func flow_as_chain__field() {rt.P("fixture.go:201:6 flow_as_chain__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__field_n{n: x}
	w := flow_as_chain__field_w{inner: inner}
	var target flow_as_chain__field_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

type flow_as_chain__elem_n struct{ n int }

func (e flow_as_chain__elem_n) Error() string {rt.P("fixture.go:220:32 flow_as_chain__elem_n.Error")
	return "n"
}

type flow_as_chain__elem_w struct{ inner error }

func (w flow_as_chain__elem_w) Error() string {rt.P("fixture.go:226:32 flow_as_chain__elem_w.Error")
	return "w"
}

func (w flow_as_chain__elem_w) Unwrap() error {rt.P("fixture.go:230:32 flow_as_chain__elem_w.Unwrap")
	return w.inner
}

func flow_as_chain__elem() {rt.P("fixture.go:234:6 flow_as_chain__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__elem_n{n: x}
	w := flow_as_chain__elem_w{inner: inner}
	var target flow_as_chain__elem_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

type flow_as_chain__ref_n struct{ n int }

func (e flow_as_chain__ref_n) Error() string {rt.P("fixture.go:252:31 flow_as_chain__ref_n.Error")
	return "n"
}

type flow_as_chain__ref_w struct{ inner error }

func (w flow_as_chain__ref_w) Error() string {rt.P("fixture.go:258:31 flow_as_chain__ref_w.Error")
	return "w"
}

func (w flow_as_chain__ref_w) Unwrap() error {rt.P("fixture.go:262:31 flow_as_chain__ref_w.Unwrap")
	return w.inner
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:266:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_as_chain__ref() {rt.P("fixture.go:270:6 flow_as_chain__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__ref_n{n: x}
	w := flow_as_chain__ref_w{inner: inner}
	var target flow_as_chain__ref_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:303:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__call_n{n: x}
	w := ctrl_1__call_w{inner: inner}
	var target ctrl_1__call_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:316:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_n struct{ n int }

func (e ctrl_1__generic_n) Error() string {rt.P("fixture.go:323:28 ctrl_1__generic_n.Error")
	return "n"
}

type ctrl_1__generic_w struct{ inner error }

func (w ctrl_1__generic_w) Error() string {rt.P("fixture.go:329:28 ctrl_1__generic_w.Error")
	return "w"
}

func (w ctrl_1__generic_w) Unwrap() error {rt.P("fixture.go:333:28 ctrl_1__generic_w.Unwrap")
	return w.inner
}

func ctrl_1__generic() {rt.P("fixture.go:337:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:342:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__generic_n{n: x}
	w := ctrl_1__generic_w{inner: inner}
	var target ctrl_1__generic_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

type ctrl_1__file_n struct{ n int }

func (e ctrl_1__file_n) Error() string {rt.P("fixture.go:358:25 ctrl_1__file_n.Error")
	return "n"
}

type ctrl_1__file_w struct{ inner error }

func (w ctrl_1__file_w) Error() string {rt.P("fixture.go:364:25 ctrl_1__file_w.Error")
	return "w"
}

func (w ctrl_1__file_w) Unwrap() error {rt.P("fixture.go:368:25 ctrl_1__file_w.Unwrap")
	return w.inner
}

func ctrl_1__file() {rt.P("fixture.go:372:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:377:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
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
	ctxCl := func() {rt.P("fixture.go:400:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var inner error = ctrl_1__closure_n{n: x}
		w := ctrl_1__closure_w{inner: inner}
		var target ctrl_1__closure_n
		ok := errors.As(w, &target)
		_ = ok
		r := target.n
		sink(r)
	}
	ctxCl()
}

type ctrl_1__iface_n struct{ n int }

func (e ctrl_1__iface_n) Error() string {rt.P("fixture.go:417:26 ctrl_1__iface_n.Error")
	return "n"
}

type ctrl_1__iface_w struct{ inner error }

func (w ctrl_1__iface_w) Error() string {rt.P("fixture.go:423:26 ctrl_1__iface_w.Error")
	return "w"
}

func (w ctrl_1__iface_w) Unwrap() error {rt.P("fixture.go:427:26 ctrl_1__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:435:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__iface_n{n: x}
	w := ctrl_1__iface_w{inner: inner}
	var target ctrl_1__iface_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:448:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_n struct{ n int }

func (e ctrl_1__field_n) Error() string {rt.P("fixture.go:456:26 ctrl_1__field_n.Error")
	return "n"
}

type ctrl_1__field_w struct{ inner error }

func (w ctrl_1__field_w) Error() string {rt.P("fixture.go:462:26 ctrl_1__field_w.Error")
	return "w"
}

func (w ctrl_1__field_w) Unwrap() error {rt.P("fixture.go:466:26 ctrl_1__field_w.Unwrap")
	return w.inner
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:472:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__field_n{n: x}
	w := ctrl_1__field_w{inner: inner}
	var target ctrl_1__field_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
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

func ctrl_1__elem() {rt.P("fixture.go:505:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__elem_n{n: x}
	w := ctrl_1__elem_w{inner: inner}
	var target ctrl_1__elem_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

type ctrl_1__ref_n struct{ n int }

func (e ctrl_1__ref_n) Error() string {rt.P("fixture.go:523:24 ctrl_1__ref_n.Error")
	return "n"
}

type ctrl_1__ref_w struct{ inner error }

func (w ctrl_1__ref_w) Error() string {rt.P("fixture.go:529:24 ctrl_1__ref_w.Error")
	return "w"
}

func (w ctrl_1__ref_w) Unwrap() error {rt.P("fixture.go:533:24 ctrl_1__ref_w.Unwrap")
	return w.inner
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:537:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:541:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__ref_n{n: x}
	w := ctrl_1__ref_w{inner: inner}
	var target ctrl_1__ref_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

type flow_as_chain_string__call_n struct{ n string }

func (e flow_as_chain_string__call_n) Error() string {rt.P("fixture.go:560:39 flow_as_chain_string__call_n.Error")
	return "n"
}

type flow_as_chain_string__call_w struct{ inner error }

func (w flow_as_chain_string__call_w) Error() string {rt.P("fixture.go:566:39 flow_as_chain_string__call_w.Error")
	return "w"
}

func (w flow_as_chain_string__call_w) Unwrap() error {rt.P("fixture.go:570:39 flow_as_chain_string__call_w.Unwrap")
	return w.inner
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:574:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string__call_n{n: x}
	w := flow_as_chain_string__call_w{inner: inner}
	var target flow_as_chain_string__call_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

func flow_as_chain_string__call() {rt.P("fixture.go:587:6 flow_as_chain_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

type flow_as_chain_string__generic_n struct{ n string }

func (e flow_as_chain_string__generic_n) Error() string {rt.P("fixture.go:594:42 flow_as_chain_string__generic_n.Error")
	return "n"
}

type flow_as_chain_string__generic_w struct{ inner error }

func (w flow_as_chain_string__generic_w) Error() string {rt.P("fixture.go:600:42 flow_as_chain_string__generic_w.Error")
	return "w"
}

func (w flow_as_chain_string__generic_w) Unwrap() error {rt.P("fixture.go:604:42 flow_as_chain_string__generic_w.Unwrap")
	return w.inner
}

func flow_as_chain_string__generic() {rt.P("fixture.go:608:6 flow_as_chain_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:613:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string__generic_n{n: x}
	w := flow_as_chain_string__generic_w{inner: inner}
	var target flow_as_chain_string__generic_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

type flow_as_chain_string__file_n struct{ n string }

func (e flow_as_chain_string__file_n) Error() string {rt.P("fixture.go:629:39 flow_as_chain_string__file_n.Error")
	return "n"
}

type flow_as_chain_string__file_w struct{ inner error }

func (w flow_as_chain_string__file_w) Error() string {rt.P("fixture.go:635:39 flow_as_chain_string__file_w.Error")
	return "w"
}

func (w flow_as_chain_string__file_w) Unwrap() error {rt.P("fixture.go:639:39 flow_as_chain_string__file_w.Unwrap")
	return w.inner
}

func flow_as_chain_string__file() {rt.P("fixture.go:643:6 flow_as_chain_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_as_chain_string__pkg() {rt.P("fixture.go:648:6 flow_as_chain_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

type flow_as_chain_string__closure_n struct{ n string }

func (e flow_as_chain_string__closure_n) Error() string {rt.P("fixture.go:655:42 flow_as_chain_string__closure_n.Error")
	return "n"
}

type flow_as_chain_string__closure_w struct{ inner error }

func (w flow_as_chain_string__closure_w) Error() string {rt.P("fixture.go:661:42 flow_as_chain_string__closure_w.Error")
	return "w"
}

func (w flow_as_chain_string__closure_w) Unwrap() error {rt.P("fixture.go:665:42 flow_as_chain_string__closure_w.Unwrap")
	return w.inner
}

func flow_as_chain_string__closure() {rt.P("fixture.go:669:6 flow_as_chain_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:671:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		var inner error = flow_as_chain_string__closure_n{n: x}
		w := flow_as_chain_string__closure_w{inner: inner}
		var target flow_as_chain_string__closure_n
		ok := errors.As(w, &target)
		_ = ok
		r := target.n
		sinkString(r)
	}
	ctxCl()
}

type flow_as_chain_string__iface_n struct{ n string }

func (e flow_as_chain_string__iface_n) Error() string {rt.P("fixture.go:688:40 flow_as_chain_string__iface_n.Error")
	return "n"
}

type flow_as_chain_string__iface_w struct{ inner error }

func (w flow_as_chain_string__iface_w) Error() string {rt.P("fixture.go:694:40 flow_as_chain_string__iface_w.Error")
	return "w"
}

func (w flow_as_chain_string__iface_w) Unwrap() error {rt.P("fixture.go:698:40 flow_as_chain_string__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:706:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string__iface_n{n: x}
	w := flow_as_chain_string__iface_w{inner: inner}
	var target flow_as_chain_string__iface_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

func flow_as_chain_string__iface() {rt.P("fixture.go:719:6 flow_as_chain_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type flow_as_chain_string__field_n struct{ n string }

func (e flow_as_chain_string__field_n) Error() string {rt.P("fixture.go:727:40 flow_as_chain_string__field_n.Error")
	return "n"
}

type flow_as_chain_string__field_w struct{ inner error }

func (w flow_as_chain_string__field_w) Error() string {rt.P("fixture.go:733:40 flow_as_chain_string__field_w.Error")
	return "w"
}

func (w flow_as_chain_string__field_w) Unwrap() error {rt.P("fixture.go:737:40 flow_as_chain_string__field_w.Unwrap")
	return w.inner
}

type ctxBoxSE struct{ f string }

func flow_as_chain_string__field() {rt.P("fixture.go:743:6 flow_as_chain_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string__field_n{n: x}
	w := flow_as_chain_string__field_w{inner: inner}
	var target flow_as_chain_string__field_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

type flow_as_chain_string__elem_n struct{ n string }

func (e flow_as_chain_string__elem_n) Error() string {rt.P("fixture.go:762:39 flow_as_chain_string__elem_n.Error")
	return "n"
}

type flow_as_chain_string__elem_w struct{ inner error }

func (w flow_as_chain_string__elem_w) Error() string {rt.P("fixture.go:768:39 flow_as_chain_string__elem_w.Error")
	return "w"
}

func (w flow_as_chain_string__elem_w) Unwrap() error {rt.P("fixture.go:772:39 flow_as_chain_string__elem_w.Unwrap")
	return w.inner
}

func flow_as_chain_string__elem() {rt.P("fixture.go:776:6 flow_as_chain_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string__elem_n{n: x}
	w := flow_as_chain_string__elem_w{inner: inner}
	var target flow_as_chain_string__elem_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

type flow_as_chain_string__ref_n struct{ n string }

func (e flow_as_chain_string__ref_n) Error() string {rt.P("fixture.go:794:38 flow_as_chain_string__ref_n.Error")
	return "n"
}

type flow_as_chain_string__ref_w struct{ inner error }

func (w flow_as_chain_string__ref_w) Error() string {rt.P("fixture.go:800:38 flow_as_chain_string__ref_w.Error")
	return "w"
}

func (w flow_as_chain_string__ref_w) Unwrap() error {rt.P("fixture.go:804:38 flow_as_chain_string__ref_w.Unwrap")
	return w.inner
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:808:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_as_chain_string__ref() {rt.P("fixture.go:812:6 flow_as_chain_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string__ref_n{n: x}
	w := flow_as_chain_string__ref_w{inner: inner}
	var target flow_as_chain_string__ref_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

type ctrl_2__call_n struct{ n string }

func (e ctrl_2__call_n) Error() string {rt.P("fixture.go:831:25 ctrl_2__call_n.Error")
	return "n"
}

type ctrl_2__call_w struct{ inner error }

func (w ctrl_2__call_w) Error() string {rt.P("fixture.go:837:25 ctrl_2__call_w.Error")
	return "w"
}

func (w ctrl_2__call_w) Unwrap() error {rt.P("fixture.go:841:25 ctrl_2__call_w.Unwrap")
	return w.inner
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:845:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__call_n{n: x}
	w := ctrl_2__call_w{inner: inner}
	var target ctrl_2__call_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:858:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

type ctrl_2__generic_n struct{ n string }

func (e ctrl_2__generic_n) Error() string {rt.P("fixture.go:865:28 ctrl_2__generic_n.Error")
	return "n"
}

type ctrl_2__generic_w struct{ inner error }

func (w ctrl_2__generic_w) Error() string {rt.P("fixture.go:871:28 ctrl_2__generic_w.Error")
	return "w"
}

func (w ctrl_2__generic_w) Unwrap() error {rt.P("fixture.go:875:28 ctrl_2__generic_w.Unwrap")
	return w.inner
}

func ctrl_2__generic() {rt.P("fixture.go:879:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:884:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__generic_n{n: x}
	w := ctrl_2__generic_w{inner: inner}
	var target ctrl_2__generic_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

type ctrl_2__file_n struct{ n string }

func (e ctrl_2__file_n) Error() string {rt.P("fixture.go:900:25 ctrl_2__file_n.Error")
	return "n"
}

type ctrl_2__file_w struct{ inner error }

func (w ctrl_2__file_w) Error() string {rt.P("fixture.go:906:25 ctrl_2__file_w.Error")
	return "w"
}

func (w ctrl_2__file_w) Unwrap() error {rt.P("fixture.go:910:25 ctrl_2__file_w.Unwrap")
	return w.inner
}

func ctrl_2__file() {rt.P("fixture.go:914:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:919:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

type ctrl_2__closure_n struct{ n string }

func (e ctrl_2__closure_n) Error() string {rt.P("fixture.go:926:28 ctrl_2__closure_n.Error")
	return "n"
}

type ctrl_2__closure_w struct{ inner error }

func (w ctrl_2__closure_w) Error() string {rt.P("fixture.go:932:28 ctrl_2__closure_w.Error")
	return "w"
}

func (w ctrl_2__closure_w) Unwrap() error {rt.P("fixture.go:936:28 ctrl_2__closure_w.Unwrap")
	return w.inner
}

func ctrl_2__closure() {rt.P("fixture.go:940:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:942:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		var inner error = ctrl_2__closure_n{n: x}
		w := ctrl_2__closure_w{inner: inner}
		var target ctrl_2__closure_n
		ok := errors.As(w, &target)
		_ = ok
		r := target.n
		sinkString(r)
	}
	ctxCl()
}

type ctrl_2__iface_n struct{ n string }

func (e ctrl_2__iface_n) Error() string {rt.P("fixture.go:959:26 ctrl_2__iface_n.Error")
	return "n"
}

type ctrl_2__iface_w struct{ inner error }

func (w ctrl_2__iface_w) Error() string {rt.P("fixture.go:965:26 ctrl_2__iface_w.Error")
	return "w"
}

func (w ctrl_2__iface_w) Unwrap() error {rt.P("fixture.go:969:26 ctrl_2__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:977:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__iface_n{n: x}
	w := ctrl_2__iface_w{inner: inner}
	var target ctrl_2__iface_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:990:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctrl_2__field_n struct{ n string }

func (e ctrl_2__field_n) Error() string {rt.P("fixture.go:998:26 ctrl_2__field_n.Error")
	return "n"
}

type ctrl_2__field_w struct{ inner error }

func (w ctrl_2__field_w) Error() string {rt.P("fixture.go:1004:26 ctrl_2__field_w.Error")
	return "w"
}

func (w ctrl_2__field_w) Unwrap() error {rt.P("fixture.go:1008:26 ctrl_2__field_w.Unwrap")
	return w.inner
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:1014:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__field_n{n: x}
	w := ctrl_2__field_w{inner: inner}
	var target ctrl_2__field_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

type ctrl_2__elem_n struct{ n string }

func (e ctrl_2__elem_n) Error() string {rt.P("fixture.go:1033:25 ctrl_2__elem_n.Error")
	return "n"
}

type ctrl_2__elem_w struct{ inner error }

func (w ctrl_2__elem_w) Error() string {rt.P("fixture.go:1039:25 ctrl_2__elem_w.Error")
	return "w"
}

func (w ctrl_2__elem_w) Unwrap() error {rt.P("fixture.go:1043:25 ctrl_2__elem_w.Unwrap")
	return w.inner
}

func ctrl_2__elem() {rt.P("fixture.go:1047:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__elem_n{n: x}
	w := ctrl_2__elem_w{inner: inner}
	var target ctrl_2__elem_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

type ctrl_2__ref_n struct{ n string }

func (e ctrl_2__ref_n) Error() string {rt.P("fixture.go:1065:24 ctrl_2__ref_n.Error")
	return "n"
}

type ctrl_2__ref_w struct{ inner error }

func (w ctrl_2__ref_w) Error() string {rt.P("fixture.go:1071:24 ctrl_2__ref_w.Error")
	return "w"
}

func (w ctrl_2__ref_w) Unwrap() error {rt.P("fixture.go:1075:24 ctrl_2__ref_w.Unwrap")
	return w.inner
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:1079:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:1083:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__ref_n{n: x}
	w := ctrl_2__ref_w{inner: inner}
	var target ctrl_2__ref_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_as_chain__call": flow_as_chain__call,
	"flow_as_chain__generic": flow_as_chain__generic,
	"flow_as_chain__file": flow_as_chain__file,
	"flow_as_chain__pkg": flow_as_chain__pkg,
	"flow_as_chain__closure": flow_as_chain__closure,
	"flow_as_chain__iface": flow_as_chain__iface,
	"flow_as_chain__field": flow_as_chain__field,
	"flow_as_chain__elem": flow_as_chain__elem,
	"flow_as_chain__ref": flow_as_chain__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_as_chain_string__call": flow_as_chain_string__call,
	"flow_as_chain_string__generic": flow_as_chain_string__generic,
	"flow_as_chain_string__file": flow_as_chain_string__file,
	"flow_as_chain_string__pkg": flow_as_chain_string__pkg,
	"flow_as_chain_string__closure": flow_as_chain_string__closure,
	"flow_as_chain_string__iface": flow_as_chain_string__iface,
	"flow_as_chain_string__field": flow_as_chain_string__field,
	"flow_as_chain_string__elem": flow_as_chain_string__elem,
	"flow_as_chain_string__ref": flow_as_chain_string__ref,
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
