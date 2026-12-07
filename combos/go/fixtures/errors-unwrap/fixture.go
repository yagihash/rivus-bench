package main

import (
	"errors"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_unwrap_method__call_n struct{ n int }

func (e flow_unwrap_method__call_n) Error() string {rt.P("fixture.go:17:37 flow_unwrap_method__call_n.Error")
	return "n"
}

type flow_unwrap_method__call_w struct{ inner error }

func (w flow_unwrap_method__call_w) Error() string {rt.P("fixture.go:23:37 flow_unwrap_method__call_w.Error")
	return "w"
}

func (w flow_unwrap_method__call_w) Unwrap() error {rt.P("fixture.go:27:37 flow_unwrap_method__call_w.Unwrap")
	return w.inner
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:31:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__call_n{n: x}
	w := flow_unwrap_method__call_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__call_n).n
	sink(r)
}

func flow_unwrap_method__call() {rt.P("fixture.go:42:6 flow_unwrap_method__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flow_unwrap_method__generic_n struct{ n int }

func (e flow_unwrap_method__generic_n) Error() string {rt.P("fixture.go:49:40 flow_unwrap_method__generic_n.Error")
	return "n"
}

type flow_unwrap_method__generic_w struct{ inner error }

func (w flow_unwrap_method__generic_w) Error() string {rt.P("fixture.go:55:40 flow_unwrap_method__generic_w.Error")
	return "w"
}

func (w flow_unwrap_method__generic_w) Unwrap() error {rt.P("fixture.go:59:40 flow_unwrap_method__generic_w.Unwrap")
	return w.inner
}

func flow_unwrap_method__generic() {rt.P("fixture.go:63:6 flow_unwrap_method__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:68:6 ctxGenE")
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

type flow_unwrap_method__closure_n struct{ n int }

func (e flow_unwrap_method__closure_n) Error() string {rt.P("fixture.go:82:40 flow_unwrap_method__closure_n.Error")
	return "n"
}

type flow_unwrap_method__closure_w struct{ inner error }

func (w flow_unwrap_method__closure_w) Error() string {rt.P("fixture.go:88:40 flow_unwrap_method__closure_w.Error")
	return "w"
}

func (w flow_unwrap_method__closure_w) Unwrap() error {rt.P("fixture.go:92:40 flow_unwrap_method__closure_w.Unwrap")
	return w.inner
}

func flow_unwrap_method__closure() {rt.P("fixture.go:96:6 flow_unwrap_method__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:98:11 func-lit")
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

func (e flow_unwrap_method__iface_n) Error() string {rt.P("fixture.go:113:38 flow_unwrap_method__iface_n.Error")
	return "n"
}

type flow_unwrap_method__iface_w struct{ inner error }

func (w flow_unwrap_method__iface_w) Error() string {rt.P("fixture.go:119:38 flow_unwrap_method__iface_w.Error")
	return "w"
}

func (w flow_unwrap_method__iface_w) Unwrap() error {rt.P("fixture.go:123:38 flow_unwrap_method__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:131:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__iface_n{n: x}
	w := flow_unwrap_method__iface_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__iface_n).n
	sink(r)
}

func flow_unwrap_method__iface() {rt.P("fixture.go:142:6 flow_unwrap_method__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_unwrap_method__field_n struct{ n int }

func (e flow_unwrap_method__field_n) Error() string {rt.P("fixture.go:150:38 flow_unwrap_method__field_n.Error")
	return "n"
}

type flow_unwrap_method__field_w struct{ inner error }

func (w flow_unwrap_method__field_w) Error() string {rt.P("fixture.go:156:38 flow_unwrap_method__field_w.Error")
	return "w"
}

func (w flow_unwrap_method__field_w) Unwrap() error {rt.P("fixture.go:160:38 flow_unwrap_method__field_w.Unwrap")
	return w.inner
}

type ctxBoxE struct{ f int }

func flow_unwrap_method__field() {rt.P("fixture.go:166:6 flow_unwrap_method__field")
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

func (e flow_unwrap_method__elem_n) Error() string {rt.P("fixture.go:183:37 flow_unwrap_method__elem_n.Error")
	return "n"
}

type flow_unwrap_method__elem_w struct{ inner error }

func (w flow_unwrap_method__elem_w) Error() string {rt.P("fixture.go:189:37 flow_unwrap_method__elem_w.Error")
	return "w"
}

func (w flow_unwrap_method__elem_w) Unwrap() error {rt.P("fixture.go:193:37 flow_unwrap_method__elem_w.Unwrap")
	return w.inner
}

func flow_unwrap_method__elem() {rt.P("fixture.go:197:6 flow_unwrap_method__elem")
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

func (e flow_unwrap_method__ref_n) Error() string {rt.P("fixture.go:213:36 flow_unwrap_method__ref_n.Error")
	return "n"
}

type flow_unwrap_method__ref_w struct{ inner error }

func (w flow_unwrap_method__ref_w) Error() string {rt.P("fixture.go:219:36 flow_unwrap_method__ref_w.Error")
	return "w"
}

func (w flow_unwrap_method__ref_w) Unwrap() error {rt.P("fixture.go:223:36 flow_unwrap_method__ref_w.Unwrap")
	return w.inner
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:227:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_unwrap_method__ref() {rt.P("fixture.go:231:6 flow_unwrap_method__ref")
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

func (e ctrl_1__call_n) Error() string {rt.P("fixture.go:248:25 ctrl_1__call_n.Error")
	return "n"
}

type ctrl_1__call_w struct{ inner error }

func (w ctrl_1__call_w) Error() string {rt.P("fixture.go:254:25 ctrl_1__call_w.Error")
	return "w"
}

func (w ctrl_1__call_w) Unwrap() error {rt.P("fixture.go:258:25 ctrl_1__call_w.Unwrap")
	return w.inner
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:262:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__call_n{n: x}
	w := ctrl_1__call_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__call_n).n
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:273:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_n struct{ n int }

func (e ctrl_1__generic_n) Error() string {rt.P("fixture.go:280:28 ctrl_1__generic_n.Error")
	return "n"
}

type ctrl_1__generic_w struct{ inner error }

func (w ctrl_1__generic_w) Error() string {rt.P("fixture.go:286:28 ctrl_1__generic_w.Error")
	return "w"
}

func (w ctrl_1__generic_w) Unwrap() error {rt.P("fixture.go:290:28 ctrl_1__generic_w.Unwrap")
	return w.inner
}

func ctrl_1__generic() {rt.P("fixture.go:294:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:299:6 ctxGenC")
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

type ctrl_1__closure_n struct{ n int }

func (e ctrl_1__closure_n) Error() string {rt.P("fixture.go:313:28 ctrl_1__closure_n.Error")
	return "n"
}

type ctrl_1__closure_w struct{ inner error }

func (w ctrl_1__closure_w) Error() string {rt.P("fixture.go:319:28 ctrl_1__closure_w.Error")
	return "w"
}

func (w ctrl_1__closure_w) Unwrap() error {rt.P("fixture.go:323:28 ctrl_1__closure_w.Unwrap")
	return w.inner
}

func ctrl_1__closure() {rt.P("fixture.go:327:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:329:11 func-lit")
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

func (e ctrl_1__iface_n) Error() string {rt.P("fixture.go:344:26 ctrl_1__iface_n.Error")
	return "n"
}

type ctrl_1__iface_w struct{ inner error }

func (w ctrl_1__iface_w) Error() string {rt.P("fixture.go:350:26 ctrl_1__iface_w.Error")
	return "w"
}

func (w ctrl_1__iface_w) Unwrap() error {rt.P("fixture.go:354:26 ctrl_1__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:362:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__iface_n{n: x}
	w := ctrl_1__iface_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__iface_n).n
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:373:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_n struct{ n int }

func (e ctrl_1__field_n) Error() string {rt.P("fixture.go:381:26 ctrl_1__field_n.Error")
	return "n"
}

type ctrl_1__field_w struct{ inner error }

func (w ctrl_1__field_w) Error() string {rt.P("fixture.go:387:26 ctrl_1__field_w.Error")
	return "w"
}

func (w ctrl_1__field_w) Unwrap() error {rt.P("fixture.go:391:26 ctrl_1__field_w.Unwrap")
	return w.inner
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:397:6 ctrl_1__field")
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

func (e ctrl_1__elem_n) Error() string {rt.P("fixture.go:414:25 ctrl_1__elem_n.Error")
	return "n"
}

type ctrl_1__elem_w struct{ inner error }

func (w ctrl_1__elem_w) Error() string {rt.P("fixture.go:420:25 ctrl_1__elem_w.Error")
	return "w"
}

func (w ctrl_1__elem_w) Unwrap() error {rt.P("fixture.go:424:25 ctrl_1__elem_w.Unwrap")
	return w.inner
}

func ctrl_1__elem() {rt.P("fixture.go:428:6 ctrl_1__elem")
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

func (e ctrl_1__ref_n) Error() string {rt.P("fixture.go:444:24 ctrl_1__ref_n.Error")
	return "n"
}

type ctrl_1__ref_w struct{ inner error }

func (w ctrl_1__ref_w) Error() string {rt.P("fixture.go:450:24 ctrl_1__ref_w.Error")
	return "w"
}

func (w ctrl_1__ref_w) Unwrap() error {rt.P("fixture.go:454:24 ctrl_1__ref_w.Unwrap")
	return w.inner
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:458:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:462:6 ctrl_1__ref")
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

var flowVariants = map[string]func(){
	"flow_unwrap_method__call": flow_unwrap_method__call,
	"flow_unwrap_method__generic": flow_unwrap_method__generic,
	"flow_unwrap_method__closure": flow_unwrap_method__closure,
	"flow_unwrap_method__iface": flow_unwrap_method__iface,
	"flow_unwrap_method__field": flow_unwrap_method__field,
	"flow_unwrap_method__elem": flow_unwrap_method__elem,
	"flow_unwrap_method__ref": flow_unwrap_method__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
