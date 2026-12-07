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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:31:6 ctxCallE")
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

func flow_as_chain__call() {rt.P("fixture.go:44:6 flow_as_chain__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flow_as_chain__generic_n struct{ n int }

func (e flow_as_chain__generic_n) Error() string {rt.P("fixture.go:51:35 flow_as_chain__generic_n.Error")
	return "n"
}

type flow_as_chain__generic_w struct{ inner error }

func (w flow_as_chain__generic_w) Error() string {rt.P("fixture.go:57:35 flow_as_chain__generic_w.Error")
	return "w"
}

func (w flow_as_chain__generic_w) Unwrap() error {rt.P("fixture.go:61:35 flow_as_chain__generic_w.Unwrap")
	return w.inner
}

func flow_as_chain__generic() {rt.P("fixture.go:65:6 flow_as_chain__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:70:6 ctxGenE")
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

type flow_as_chain__closure_n struct{ n int }

func (e flow_as_chain__closure_n) Error() string {rt.P("fixture.go:86:35 flow_as_chain__closure_n.Error")
	return "n"
}

type flow_as_chain__closure_w struct{ inner error }

func (w flow_as_chain__closure_w) Error() string {rt.P("fixture.go:92:35 flow_as_chain__closure_w.Error")
	return "w"
}

func (w flow_as_chain__closure_w) Unwrap() error {rt.P("fixture.go:96:35 flow_as_chain__closure_w.Unwrap")
	return w.inner
}

func flow_as_chain__closure() {rt.P("fixture.go:100:6 flow_as_chain__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:102:11 func-lit")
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

func (e flow_as_chain__iface_n) Error() string {rt.P("fixture.go:119:33 flow_as_chain__iface_n.Error")
	return "n"
}

type flow_as_chain__iface_w struct{ inner error }

func (w flow_as_chain__iface_w) Error() string {rt.P("fixture.go:125:33 flow_as_chain__iface_w.Error")
	return "w"
}

func (w flow_as_chain__iface_w) Unwrap() error {rt.P("fixture.go:129:33 flow_as_chain__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:137:17 ctxImplE.Run")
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

func flow_as_chain__iface() {rt.P("fixture.go:150:6 flow_as_chain__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_as_chain__field_n struct{ n int }

func (e flow_as_chain__field_n) Error() string {rt.P("fixture.go:158:33 flow_as_chain__field_n.Error")
	return "n"
}

type flow_as_chain__field_w struct{ inner error }

func (w flow_as_chain__field_w) Error() string {rt.P("fixture.go:164:33 flow_as_chain__field_w.Error")
	return "w"
}

func (w flow_as_chain__field_w) Unwrap() error {rt.P("fixture.go:168:33 flow_as_chain__field_w.Unwrap")
	return w.inner
}

type ctxBoxE struct{ f int }

func flow_as_chain__field() {rt.P("fixture.go:174:6 flow_as_chain__field")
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

func (e flow_as_chain__elem_n) Error() string {rt.P("fixture.go:193:32 flow_as_chain__elem_n.Error")
	return "n"
}

type flow_as_chain__elem_w struct{ inner error }

func (w flow_as_chain__elem_w) Error() string {rt.P("fixture.go:199:32 flow_as_chain__elem_w.Error")
	return "w"
}

func (w flow_as_chain__elem_w) Unwrap() error {rt.P("fixture.go:203:32 flow_as_chain__elem_w.Unwrap")
	return w.inner
}

func flow_as_chain__elem() {rt.P("fixture.go:207:6 flow_as_chain__elem")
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

func (e flow_as_chain__ref_n) Error() string {rt.P("fixture.go:225:31 flow_as_chain__ref_n.Error")
	return "n"
}

type flow_as_chain__ref_w struct{ inner error }

func (w flow_as_chain__ref_w) Error() string {rt.P("fixture.go:231:31 flow_as_chain__ref_w.Error")
	return "w"
}

func (w flow_as_chain__ref_w) Unwrap() error {rt.P("fixture.go:235:31 flow_as_chain__ref_w.Unwrap")
	return w.inner
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:239:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_as_chain__ref() {rt.P("fixture.go:243:6 flow_as_chain__ref")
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

func (e ctrl_1__call_n) Error() string {rt.P("fixture.go:262:25 ctrl_1__call_n.Error")
	return "n"
}

type ctrl_1__call_w struct{ inner error }

func (w ctrl_1__call_w) Error() string {rt.P("fixture.go:268:25 ctrl_1__call_w.Error")
	return "w"
}

func (w ctrl_1__call_w) Unwrap() error {rt.P("fixture.go:272:25 ctrl_1__call_w.Unwrap")
	return w.inner
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:276:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:289:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_n struct{ n int }

func (e ctrl_1__generic_n) Error() string {rt.P("fixture.go:296:28 ctrl_1__generic_n.Error")
	return "n"
}

type ctrl_1__generic_w struct{ inner error }

func (w ctrl_1__generic_w) Error() string {rt.P("fixture.go:302:28 ctrl_1__generic_w.Error")
	return "w"
}

func (w ctrl_1__generic_w) Unwrap() error {rt.P("fixture.go:306:28 ctrl_1__generic_w.Unwrap")
	return w.inner
}

func ctrl_1__generic() {rt.P("fixture.go:310:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:315:6 ctxGenC")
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

type ctrl_1__closure_n struct{ n int }

func (e ctrl_1__closure_n) Error() string {rt.P("fixture.go:331:28 ctrl_1__closure_n.Error")
	return "n"
}

type ctrl_1__closure_w struct{ inner error }

func (w ctrl_1__closure_w) Error() string {rt.P("fixture.go:337:28 ctrl_1__closure_w.Error")
	return "w"
}

func (w ctrl_1__closure_w) Unwrap() error {rt.P("fixture.go:341:28 ctrl_1__closure_w.Unwrap")
	return w.inner
}

func ctrl_1__closure() {rt.P("fixture.go:345:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:347:11 func-lit")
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

func (e ctrl_1__iface_n) Error() string {rt.P("fixture.go:364:26 ctrl_1__iface_n.Error")
	return "n"
}

type ctrl_1__iface_w struct{ inner error }

func (w ctrl_1__iface_w) Error() string {rt.P("fixture.go:370:26 ctrl_1__iface_w.Error")
	return "w"
}

func (w ctrl_1__iface_w) Unwrap() error {rt.P("fixture.go:374:26 ctrl_1__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:382:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:395:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_n struct{ n int }

func (e ctrl_1__field_n) Error() string {rt.P("fixture.go:403:26 ctrl_1__field_n.Error")
	return "n"
}

type ctrl_1__field_w struct{ inner error }

func (w ctrl_1__field_w) Error() string {rt.P("fixture.go:409:26 ctrl_1__field_w.Error")
	return "w"
}

func (w ctrl_1__field_w) Unwrap() error {rt.P("fixture.go:413:26 ctrl_1__field_w.Unwrap")
	return w.inner
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:419:6 ctrl_1__field")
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

func (e ctrl_1__elem_n) Error() string {rt.P("fixture.go:438:25 ctrl_1__elem_n.Error")
	return "n"
}

type ctrl_1__elem_w struct{ inner error }

func (w ctrl_1__elem_w) Error() string {rt.P("fixture.go:444:25 ctrl_1__elem_w.Error")
	return "w"
}

func (w ctrl_1__elem_w) Unwrap() error {rt.P("fixture.go:448:25 ctrl_1__elem_w.Unwrap")
	return w.inner
}

func ctrl_1__elem() {rt.P("fixture.go:452:6 ctrl_1__elem")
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

func (e ctrl_1__ref_n) Error() string {rt.P("fixture.go:470:24 ctrl_1__ref_n.Error")
	return "n"
}

type ctrl_1__ref_w struct{ inner error }

func (w ctrl_1__ref_w) Error() string {rt.P("fixture.go:476:24 ctrl_1__ref_w.Error")
	return "w"
}

func (w ctrl_1__ref_w) Unwrap() error {rt.P("fixture.go:480:24 ctrl_1__ref_w.Unwrap")
	return w.inner
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:484:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:488:6 ctrl_1__ref")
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
