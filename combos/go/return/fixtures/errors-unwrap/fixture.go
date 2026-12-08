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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:31:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__call_n{n: x}
	w := flow_unwrap_method__call_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__call_n).n
	return r
}

func flow_unwrap_method__call() {rt.P("fixture.go:42:6 flow_unwrap_method__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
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
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:70:6 ctxGenE")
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

type flow_unwrap_method__closure_n struct{ n int }

func (e flow_unwrap_method__closure_n) Error() string {rt.P("fixture.go:84:40 flow_unwrap_method__closure_n.Error")
	return "n"
}

type flow_unwrap_method__closure_w struct{ inner error }

func (w flow_unwrap_method__closure_w) Error() string {rt.P("fixture.go:90:40 flow_unwrap_method__closure_w.Error")
	return "w"
}

func (w flow_unwrap_method__closure_w) Unwrap() error {rt.P("fixture.go:94:40 flow_unwrap_method__closure_w.Unwrap")
	return w.inner
}

func flow_unwrap_method__closure() {rt.P("fixture.go:98:6 flow_unwrap_method__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:100:11 func-lit")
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

func (e flow_unwrap_method__iface_n) Error() string {rt.P("fixture.go:116:38 flow_unwrap_method__iface_n.Error")
	return "n"
}

type flow_unwrap_method__iface_w struct{ inner error }

func (w flow_unwrap_method__iface_w) Error() string {rt.P("fixture.go:122:38 flow_unwrap_method__iface_w.Error")
	return "w"
}

func (w flow_unwrap_method__iface_w) Unwrap() error {rt.P("fixture.go:126:38 flow_unwrap_method__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:134:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__iface_n{n: x}
	w := flow_unwrap_method__iface_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__iface_n).n
	return r
}

func flow_unwrap_method__iface() {rt.P("fixture.go:145:6 flow_unwrap_method__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_unwrap_method__field_n struct{ n int }

func (e flow_unwrap_method__field_n) Error() string {rt.P("fixture.go:154:38 flow_unwrap_method__field_n.Error")
	return "n"
}

type flow_unwrap_method__field_w struct{ inner error }

func (w flow_unwrap_method__field_w) Error() string {rt.P("fixture.go:160:38 flow_unwrap_method__field_w.Error")
	return "w"
}

func (w flow_unwrap_method__field_w) Unwrap() error {rt.P("fixture.go:164:38 flow_unwrap_method__field_w.Unwrap")
	return w.inner
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:170:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__field_n{n: x}
	w := flow_unwrap_method__field_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__field_n).n
	ctxB.f = r
}

func flow_unwrap_method__field() {rt.P("fixture.go:181:6 flow_unwrap_method__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_unwrap_method__elem_n struct{ n int }

func (e flow_unwrap_method__elem_n) Error() string {rt.P("fixture.go:191:37 flow_unwrap_method__elem_n.Error")
	return "n"
}

type flow_unwrap_method__elem_w struct{ inner error }

func (w flow_unwrap_method__elem_w) Error() string {rt.P("fixture.go:197:37 flow_unwrap_method__elem_w.Error")
	return "w"
}

func (w flow_unwrap_method__elem_w) Unwrap() error {rt.P("fixture.go:201:37 flow_unwrap_method__elem_w.Unwrap")
	return w.inner
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:205:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__elem_n{n: x}
	w := flow_unwrap_method__elem_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__elem_n).n
	return []int{r}
}

func flow_unwrap_method__elem() {rt.P("fixture.go:216:6 flow_unwrap_method__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_unwrap_method__ref_n struct{ n int }

func (e flow_unwrap_method__ref_n) Error() string {rt.P("fixture.go:225:36 flow_unwrap_method__ref_n.Error")
	return "n"
}

type flow_unwrap_method__ref_w struct{ inner error }

func (w flow_unwrap_method__ref_w) Error() string {rt.P("fixture.go:231:36 flow_unwrap_method__ref_w.Error")
	return "w"
}

func (w flow_unwrap_method__ref_w) Unwrap() error {rt.P("fixture.go:235:36 flow_unwrap_method__ref_w.Unwrap")
	return w.inner
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:239:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__ref_n{n: x}
	w := flow_unwrap_method__ref_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__ref_n).n
	*ctxO = r
}

func flow_unwrap_method__ref() {rt.P("fixture.go:250:6 flow_unwrap_method__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_n struct{ n int }

func (e ctrl_1__call_n) Error() string {rt.P("fixture.go:260:25 ctrl_1__call_n.Error")
	return "n"
}

type ctrl_1__call_w struct{ inner error }

func (w ctrl_1__call_w) Error() string {rt.P("fixture.go:266:25 ctrl_1__call_w.Error")
	return "w"
}

func (w ctrl_1__call_w) Unwrap() error {rt.P("fixture.go:270:25 ctrl_1__call_w.Unwrap")
	return w.inner
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:274:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__call_n{n: x}
	w := ctrl_1__call_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__call_n).n
	return r
}

func ctrl_1__call() {rt.P("fixture.go:285:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_n struct{ n int }

func (e ctrl_1__generic_n) Error() string {rt.P("fixture.go:293:28 ctrl_1__generic_n.Error")
	return "n"
}

type ctrl_1__generic_w struct{ inner error }

func (w ctrl_1__generic_w) Error() string {rt.P("fixture.go:299:28 ctrl_1__generic_w.Error")
	return "w"
}

func (w ctrl_1__generic_w) Unwrap() error {rt.P("fixture.go:303:28 ctrl_1__generic_w.Unwrap")
	return w.inner
}

func ctrl_1__generic() {rt.P("fixture.go:307:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:313:6 ctxGenC")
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

type ctrl_1__closure_n struct{ n int }

func (e ctrl_1__closure_n) Error() string {rt.P("fixture.go:327:28 ctrl_1__closure_n.Error")
	return "n"
}

type ctrl_1__closure_w struct{ inner error }

func (w ctrl_1__closure_w) Error() string {rt.P("fixture.go:333:28 ctrl_1__closure_w.Error")
	return "w"
}

func (w ctrl_1__closure_w) Unwrap() error {rt.P("fixture.go:337:28 ctrl_1__closure_w.Unwrap")
	return w.inner
}

func ctrl_1__closure() {rt.P("fixture.go:341:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:343:11 func-lit")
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

func (e ctrl_1__iface_n) Error() string {rt.P("fixture.go:359:26 ctrl_1__iface_n.Error")
	return "n"
}

type ctrl_1__iface_w struct{ inner error }

func (w ctrl_1__iface_w) Error() string {rt.P("fixture.go:365:26 ctrl_1__iface_w.Error")
	return "w"
}

func (w ctrl_1__iface_w) Unwrap() error {rt.P("fixture.go:369:26 ctrl_1__iface_w.Unwrap")
	return w.inner
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:377:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__iface_n{n: x}
	w := ctrl_1__iface_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__iface_n).n
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:388:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_n struct{ n int }

func (e ctrl_1__field_n) Error() string {rt.P("fixture.go:397:26 ctrl_1__field_n.Error")
	return "n"
}

type ctrl_1__field_w struct{ inner error }

func (w ctrl_1__field_w) Error() string {rt.P("fixture.go:403:26 ctrl_1__field_w.Error")
	return "w"
}

func (w ctrl_1__field_w) Unwrap() error {rt.P("fixture.go:407:26 ctrl_1__field_w.Unwrap")
	return w.inner
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:413:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__field_n{n: x}
	w := ctrl_1__field_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__field_n).n
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:424:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_n struct{ n int }

func (e ctrl_1__elem_n) Error() string {rt.P("fixture.go:434:25 ctrl_1__elem_n.Error")
	return "n"
}

type ctrl_1__elem_w struct{ inner error }

func (w ctrl_1__elem_w) Error() string {rt.P("fixture.go:440:25 ctrl_1__elem_w.Error")
	return "w"
}

func (w ctrl_1__elem_w) Unwrap() error {rt.P("fixture.go:444:25 ctrl_1__elem_w.Unwrap")
	return w.inner
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:448:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__elem_n{n: x}
	w := ctrl_1__elem_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__elem_n).n
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:459:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_n struct{ n int }

func (e ctrl_1__ref_n) Error() string {rt.P("fixture.go:468:24 ctrl_1__ref_n.Error")
	return "n"
}

type ctrl_1__ref_w struct{ inner error }

func (w ctrl_1__ref_w) Error() string {rt.P("fixture.go:474:24 ctrl_1__ref_w.Error")
	return "w"
}

func (w ctrl_1__ref_w) Unwrap() error {rt.P("fixture.go:478:24 ctrl_1__ref_w.Unwrap")
	return w.inner
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:482:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__ref_n{n: x}
	w := ctrl_1__ref_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__ref_n).n
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:493:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
