package main

import (
	"errors"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/errors-as/carrier"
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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:32:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__call_n{n: x}
	w := flow_as_chain__call_w{inner: inner}
	var target flow_as_chain__call_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	return r
}

func flow_as_chain__call() {rt.P("fixture.go:45:6 flow_as_chain__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flow_as_chain__generic_n struct{ n int }

func (e flow_as_chain__generic_n) Error() string {rt.P("fixture.go:53:35 flow_as_chain__generic_n.Error")
	return "n"
}

type flow_as_chain__generic_w struct{ inner error }

func (w flow_as_chain__generic_w) Error() string {rt.P("fixture.go:59:35 flow_as_chain__generic_w.Error")
	return "w"
}

func (w flow_as_chain__generic_w) Unwrap() error {rt.P("fixture.go:63:35 flow_as_chain__generic_w.Unwrap")
	return w.inner
}

func flow_as_chain__generic() {rt.P("fixture.go:67:6 flow_as_chain__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:73:6 ctxGenE")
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
	return r
}

type flow_as_chain__file_n struct{ n int }

func (e flow_as_chain__file_n) Error() string {rt.P("fixture.go:89:32 flow_as_chain__file_n.Error")
	return "n"
}

type flow_as_chain__file_w struct{ inner error }

func (w flow_as_chain__file_w) Error() string {rt.P("fixture.go:95:32 flow_as_chain__file_w.Error")
	return "w"
}

func (w flow_as_chain__file_w) Unwrap() error {rt.P("fixture.go:99:32 flow_as_chain__file_w.Unwrap")
	return w.inner
}

func flow_as_chain__file() {rt.P("fixture.go:103:6 flow_as_chain__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_as_chain__pkg() {rt.P("fixture.go:109:6 flow_as_chain__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flow_as_chain__closure_n struct{ n int }

func (e flow_as_chain__closure_n) Error() string {rt.P("fixture.go:117:35 flow_as_chain__closure_n.Error")
	return "n"
}

type flow_as_chain__closure_w struct{ inner error }

func (w flow_as_chain__closure_w) Error() string {rt.P("fixture.go:123:35 flow_as_chain__closure_w.Error")
	return "w"
}

func (w flow_as_chain__closure_w) Unwrap() error {rt.P("fixture.go:127:35 flow_as_chain__closure_w.Unwrap")
	return w.inner
}

func flow_as_chain__closure() {rt.P("fixture.go:131:6 flow_as_chain__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:133:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var inner error = flow_as_chain__closure_n{n: x}
		w := flow_as_chain__closure_w{inner: inner}
		var target flow_as_chain__closure_n
		ok := errors.As(w, &target)
		_ = ok
		r := target.n
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flow_as_chain__iface_n struct{ n int }

func (e flow_as_chain__iface_n) Error() string {rt.P("fixture.go:151:33 flow_as_chain__iface_n.Error")
	return "n"
}

type flow_as_chain__iface_w struct{ inner error }

func (w flow_as_chain__iface_w) Error() string {rt.P("fixture.go:157:33 flow_as_chain__iface_w.Error")
	return "w"
}

func (w flow_as_chain__iface_w) Unwrap() error {rt.P("fixture.go:161:33 flow_as_chain__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:169:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__iface_n{n: x}
	w := flow_as_chain__iface_w{inner: inner}
	var target flow_as_chain__iface_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	return r
}

func flow_as_chain__iface() {rt.P("fixture.go:182:6 flow_as_chain__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_as_chain__field_n struct{ n int }

func (e flow_as_chain__field_n) Error() string {rt.P("fixture.go:191:33 flow_as_chain__field_n.Error")
	return "n"
}

type flow_as_chain__field_w struct{ inner error }

func (w flow_as_chain__field_w) Error() string {rt.P("fixture.go:197:33 flow_as_chain__field_w.Error")
	return "w"
}

func (w flow_as_chain__field_w) Unwrap() error {rt.P("fixture.go:201:33 flow_as_chain__field_w.Unwrap")
	return w.inner
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:207:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__field_n{n: x}
	w := flow_as_chain__field_w{inner: inner}
	var target flow_as_chain__field_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	ctxB.f = r
}

func flow_as_chain__field() {rt.P("fixture.go:220:6 flow_as_chain__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_as_chain__elem_n struct{ n int }

func (e flow_as_chain__elem_n) Error() string {rt.P("fixture.go:230:32 flow_as_chain__elem_n.Error")
	return "n"
}

type flow_as_chain__elem_w struct{ inner error }

func (w flow_as_chain__elem_w) Error() string {rt.P("fixture.go:236:32 flow_as_chain__elem_w.Error")
	return "w"
}

func (w flow_as_chain__elem_w) Unwrap() error {rt.P("fixture.go:240:32 flow_as_chain__elem_w.Unwrap")
	return w.inner
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:244:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__elem_n{n: x}
	w := flow_as_chain__elem_w{inner: inner}
	var target flow_as_chain__elem_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	return []int{r}
}

func flow_as_chain__elem() {rt.P("fixture.go:257:6 flow_as_chain__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_as_chain__ref_n struct{ n int }

func (e flow_as_chain__ref_n) Error() string {rt.P("fixture.go:266:31 flow_as_chain__ref_n.Error")
	return "n"
}

type flow_as_chain__ref_w struct{ inner error }

func (w flow_as_chain__ref_w) Error() string {rt.P("fixture.go:272:31 flow_as_chain__ref_w.Error")
	return "w"
}

func (w flow_as_chain__ref_w) Unwrap() error {rt.P("fixture.go:276:31 flow_as_chain__ref_w.Unwrap")
	return w.inner
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:280:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__ref_n{n: x}
	w := flow_as_chain__ref_w{inner: inner}
	var target flow_as_chain__ref_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	*ctxO = r
}

func flow_as_chain__ref() {rt.P("fixture.go:293:6 flow_as_chain__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_n struct{ n int }

func (e ctrl_1__call_n) Error() string {rt.P("fixture.go:303:25 ctrl_1__call_n.Error")
	return "n"
}

type ctrl_1__call_w struct{ inner error }

func (w ctrl_1__call_w) Error() string {rt.P("fixture.go:309:25 ctrl_1__call_w.Error")
	return "w"
}

func (w ctrl_1__call_w) Unwrap() error {rt.P("fixture.go:313:25 ctrl_1__call_w.Unwrap")
	return w.inner
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:317:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__call_n{n: x}
	w := ctrl_1__call_w{inner: inner}
	var target ctrl_1__call_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	return r
}

func ctrl_1__call() {rt.P("fixture.go:330:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_n struct{ n int }

func (e ctrl_1__generic_n) Error() string {rt.P("fixture.go:338:28 ctrl_1__generic_n.Error")
	return "n"
}

type ctrl_1__generic_w struct{ inner error }

func (w ctrl_1__generic_w) Error() string {rt.P("fixture.go:344:28 ctrl_1__generic_w.Error")
	return "w"
}

func (w ctrl_1__generic_w) Unwrap() error {rt.P("fixture.go:348:28 ctrl_1__generic_w.Unwrap")
	return w.inner
}

func ctrl_1__generic() {rt.P("fixture.go:352:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:358:6 ctxGenC")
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
	return r
}

type ctrl_1__file_n struct{ n int }

func (e ctrl_1__file_n) Error() string {rt.P("fixture.go:374:25 ctrl_1__file_n.Error")
	return "n"
}

type ctrl_1__file_w struct{ inner error }

func (w ctrl_1__file_w) Error() string {rt.P("fixture.go:380:25 ctrl_1__file_w.Error")
	return "w"
}

func (w ctrl_1__file_w) Unwrap() error {rt.P("fixture.go:384:25 ctrl_1__file_w.Unwrap")
	return w.inner
}

func ctrl_1__file() {rt.P("fixture.go:388:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:394:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type ctrl_1__closure_n struct{ n int }

func (e ctrl_1__closure_n) Error() string {rt.P("fixture.go:402:28 ctrl_1__closure_n.Error")
	return "n"
}

type ctrl_1__closure_w struct{ inner error }

func (w ctrl_1__closure_w) Error() string {rt.P("fixture.go:408:28 ctrl_1__closure_w.Error")
	return "w"
}

func (w ctrl_1__closure_w) Unwrap() error {rt.P("fixture.go:412:28 ctrl_1__closure_w.Unwrap")
	return w.inner
}

func ctrl_1__closure() {rt.P("fixture.go:416:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:418:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var inner error = ctrl_1__closure_n{n: x}
		w := ctrl_1__closure_w{inner: inner}
		var target ctrl_1__closure_n
		ok := errors.As(w, &target)
		_ = ok
		r := target.n
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctrl_1__iface_n struct{ n int }

func (e ctrl_1__iface_n) Error() string {rt.P("fixture.go:436:26 ctrl_1__iface_n.Error")
	return "n"
}

type ctrl_1__iface_w struct{ inner error }

func (w ctrl_1__iface_w) Error() string {rt.P("fixture.go:442:26 ctrl_1__iface_w.Error")
	return "w"
}

func (w ctrl_1__iface_w) Unwrap() error {rt.P("fixture.go:446:26 ctrl_1__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:454:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__iface_n{n: x}
	w := ctrl_1__iface_w{inner: inner}
	var target ctrl_1__iface_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:467:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_n struct{ n int }

func (e ctrl_1__field_n) Error() string {rt.P("fixture.go:476:26 ctrl_1__field_n.Error")
	return "n"
}

type ctrl_1__field_w struct{ inner error }

func (w ctrl_1__field_w) Error() string {rt.P("fixture.go:482:26 ctrl_1__field_w.Error")
	return "w"
}

func (w ctrl_1__field_w) Unwrap() error {rt.P("fixture.go:486:26 ctrl_1__field_w.Unwrap")
	return w.inner
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:492:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__field_n{n: x}
	w := ctrl_1__field_w{inner: inner}
	var target ctrl_1__field_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:505:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_n struct{ n int }

func (e ctrl_1__elem_n) Error() string {rt.P("fixture.go:515:25 ctrl_1__elem_n.Error")
	return "n"
}

type ctrl_1__elem_w struct{ inner error }

func (w ctrl_1__elem_w) Error() string {rt.P("fixture.go:521:25 ctrl_1__elem_w.Error")
	return "w"
}

func (w ctrl_1__elem_w) Unwrap() error {rt.P("fixture.go:525:25 ctrl_1__elem_w.Unwrap")
	return w.inner
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:529:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__elem_n{n: x}
	w := ctrl_1__elem_w{inner: inner}
	var target ctrl_1__elem_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:542:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_n struct{ n int }

func (e ctrl_1__ref_n) Error() string {rt.P("fixture.go:551:24 ctrl_1__ref_n.Error")
	return "n"
}

type ctrl_1__ref_w struct{ inner error }

func (w ctrl_1__ref_w) Error() string {rt.P("fixture.go:557:24 ctrl_1__ref_w.Error")
	return "w"
}

func (w ctrl_1__ref_w) Unwrap() error {rt.P("fixture.go:561:24 ctrl_1__ref_w.Unwrap")
	return w.inner
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:565:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__ref_n{n: x}
	w := ctrl_1__ref_w{inner: inner}
	var target ctrl_1__ref_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:578:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
}
