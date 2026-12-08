package main

import (
	"errors"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_as_chain__call_n struct{ n int }

func (e flow_as_chain__call_n) Error() string {rt.P("fixture.go:17:32 flow_as_chain__call_n.Error")
	return "n"
}

type flow_as_chain__call_w struct{ inner error }

func (w flow_as_chain__call_w) Error() string {rt.P("fixture.go:23:32 flow_as_chain__call_w.Error")
	return "w"
}

func (w flow_as_chain__call_w) Unwrap() error {rt.P("fixture.go:27:32 flow_as_chain__call_w.Unwrap")
	return w.inner
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:31:6 ctxCallE")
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

func flow_as_chain__call() {rt.P("fixture.go:44:6 flow_as_chain__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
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
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:72:6 ctxGenE")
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

type flow_as_chain__closure_n struct{ n int }

func (e flow_as_chain__closure_n) Error() string {rt.P("fixture.go:88:35 flow_as_chain__closure_n.Error")
	return "n"
}

type flow_as_chain__closure_w struct{ inner error }

func (w flow_as_chain__closure_w) Error() string {rt.P("fixture.go:94:35 flow_as_chain__closure_w.Error")
	return "w"
}

func (w flow_as_chain__closure_w) Unwrap() error {rt.P("fixture.go:98:35 flow_as_chain__closure_w.Unwrap")
	return w.inner
}

func flow_as_chain__closure() {rt.P("fixture.go:102:6 flow_as_chain__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:104:11 func-lit")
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

func (e flow_as_chain__iface_n) Error() string {rt.P("fixture.go:122:33 flow_as_chain__iface_n.Error")
	return "n"
}

type flow_as_chain__iface_w struct{ inner error }

func (w flow_as_chain__iface_w) Error() string {rt.P("fixture.go:128:33 flow_as_chain__iface_w.Error")
	return "w"
}

func (w flow_as_chain__iface_w) Unwrap() error {rt.P("fixture.go:132:33 flow_as_chain__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:140:17 ctxImplE.Run")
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

func flow_as_chain__iface() {rt.P("fixture.go:153:6 flow_as_chain__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_as_chain__field_n struct{ n int }

func (e flow_as_chain__field_n) Error() string {rt.P("fixture.go:162:33 flow_as_chain__field_n.Error")
	return "n"
}

type flow_as_chain__field_w struct{ inner error }

func (w flow_as_chain__field_w) Error() string {rt.P("fixture.go:168:33 flow_as_chain__field_w.Error")
	return "w"
}

func (w flow_as_chain__field_w) Unwrap() error {rt.P("fixture.go:172:33 flow_as_chain__field_w.Unwrap")
	return w.inner
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:178:22 ctxBoxE.Run")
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

func flow_as_chain__field() {rt.P("fixture.go:191:6 flow_as_chain__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_as_chain__elem_n struct{ n int }

func (e flow_as_chain__elem_n) Error() string {rt.P("fixture.go:201:32 flow_as_chain__elem_n.Error")
	return "n"
}

type flow_as_chain__elem_w struct{ inner error }

func (w flow_as_chain__elem_w) Error() string {rt.P("fixture.go:207:32 flow_as_chain__elem_w.Error")
	return "w"
}

func (w flow_as_chain__elem_w) Unwrap() error {rt.P("fixture.go:211:32 flow_as_chain__elem_w.Unwrap")
	return w.inner
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:215:6 ctxElemE")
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

func flow_as_chain__elem() {rt.P("fixture.go:228:6 flow_as_chain__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_as_chain__ref_n struct{ n int }

func (e flow_as_chain__ref_n) Error() string {rt.P("fixture.go:237:31 flow_as_chain__ref_n.Error")
	return "n"
}

type flow_as_chain__ref_w struct{ inner error }

func (w flow_as_chain__ref_w) Error() string {rt.P("fixture.go:243:31 flow_as_chain__ref_w.Error")
	return "w"
}

func (w flow_as_chain__ref_w) Unwrap() error {rt.P("fixture.go:247:31 flow_as_chain__ref_w.Unwrap")
	return w.inner
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:251:6 ctxOutE")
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

func flow_as_chain__ref() {rt.P("fixture.go:264:6 flow_as_chain__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_n struct{ n int }

func (e ctrl_1__call_n) Error() string {rt.P("fixture.go:274:25 ctrl_1__call_n.Error")
	return "n"
}

type ctrl_1__call_w struct{ inner error }

func (w ctrl_1__call_w) Error() string {rt.P("fixture.go:280:25 ctrl_1__call_w.Error")
	return "w"
}

func (w ctrl_1__call_w) Unwrap() error {rt.P("fixture.go:284:25 ctrl_1__call_w.Unwrap")
	return w.inner
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:288:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:301:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_n struct{ n int }

func (e ctrl_1__generic_n) Error() string {rt.P("fixture.go:309:28 ctrl_1__generic_n.Error")
	return "n"
}

type ctrl_1__generic_w struct{ inner error }

func (w ctrl_1__generic_w) Error() string {rt.P("fixture.go:315:28 ctrl_1__generic_w.Error")
	return "w"
}

func (w ctrl_1__generic_w) Unwrap() error {rt.P("fixture.go:319:28 ctrl_1__generic_w.Unwrap")
	return w.inner
}

func ctrl_1__generic() {rt.P("fixture.go:323:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:329:6 ctxGenC")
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

type ctrl_1__closure_n struct{ n int }

func (e ctrl_1__closure_n) Error() string {rt.P("fixture.go:345:28 ctrl_1__closure_n.Error")
	return "n"
}

type ctrl_1__closure_w struct{ inner error }

func (w ctrl_1__closure_w) Error() string {rt.P("fixture.go:351:28 ctrl_1__closure_w.Error")
	return "w"
}

func (w ctrl_1__closure_w) Unwrap() error {rt.P("fixture.go:355:28 ctrl_1__closure_w.Unwrap")
	return w.inner
}

func ctrl_1__closure() {rt.P("fixture.go:359:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:361:11 func-lit")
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

func (e ctrl_1__iface_n) Error() string {rt.P("fixture.go:379:26 ctrl_1__iface_n.Error")
	return "n"
}

type ctrl_1__iface_w struct{ inner error }

func (w ctrl_1__iface_w) Error() string {rt.P("fixture.go:385:26 ctrl_1__iface_w.Error")
	return "w"
}

func (w ctrl_1__iface_w) Unwrap() error {rt.P("fixture.go:389:26 ctrl_1__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:397:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:410:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_n struct{ n int }

func (e ctrl_1__field_n) Error() string {rt.P("fixture.go:419:26 ctrl_1__field_n.Error")
	return "n"
}

type ctrl_1__field_w struct{ inner error }

func (w ctrl_1__field_w) Error() string {rt.P("fixture.go:425:26 ctrl_1__field_w.Error")
	return "w"
}

func (w ctrl_1__field_w) Unwrap() error {rt.P("fixture.go:429:26 ctrl_1__field_w.Unwrap")
	return w.inner
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:435:22 ctxBoxC.Run")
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

func ctrl_1__field() {rt.P("fixture.go:448:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_n struct{ n int }

func (e ctrl_1__elem_n) Error() string {rt.P("fixture.go:458:25 ctrl_1__elem_n.Error")
	return "n"
}

type ctrl_1__elem_w struct{ inner error }

func (w ctrl_1__elem_w) Error() string {rt.P("fixture.go:464:25 ctrl_1__elem_w.Error")
	return "w"
}

func (w ctrl_1__elem_w) Unwrap() error {rt.P("fixture.go:468:25 ctrl_1__elem_w.Unwrap")
	return w.inner
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:472:6 ctxElemC")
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

func ctrl_1__elem() {rt.P("fixture.go:485:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_n struct{ n int }

func (e ctrl_1__ref_n) Error() string {rt.P("fixture.go:494:24 ctrl_1__ref_n.Error")
	return "n"
}

type ctrl_1__ref_w struct{ inner error }

func (w ctrl_1__ref_w) Error() string {rt.P("fixture.go:500:24 ctrl_1__ref_w.Error")
	return "w"
}

func (w ctrl_1__ref_w) Unwrap() error {rt.P("fixture.go:504:24 ctrl_1__ref_w.Unwrap")
	return w.inner
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:508:6 ctxOutC")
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

func ctrl_1__ref() {rt.P("fixture.go:521:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_as_chain__call": flow_as_chain__call,
	"flow_as_chain__generic": flow_as_chain__generic,
	"flow_as_chain__closure": flow_as_chain__closure,
	"flow_as_chain__iface": flow_as_chain__iface,
	"flow_as_chain__field": flow_as_chain__field,
	"flow_as_chain__elem": flow_as_chain__elem,
	"flow_as_chain__ref": flow_as_chain__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
