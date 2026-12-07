package main

import (
	"errors"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/errors-is/carrier"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_is_method__call_is struct{ n int }

func (e flow_is_method__call_is) Error() string {rt.P("fixture.go:18:34 flow_is_method__call_is.Error")
	return "is"
}

func (e flow_is_method__call_is) Is(t error) bool {rt.P("fixture.go:22:34 flow_is_method__call_is.Is")
	return flow_is_method__call_odd(e.n)
}

func flow_is_method__call_odd(v any) bool {rt.P("fixture.go:26:6 flow_is_method__call_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:36:6 ctxCallI")
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__call_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

func flow_is_method__call() {rt.P("fixture.go:50:6 flow_is_method__call")
	ctxS := source()
	ctxCallI(ctxS)
}

type flow_is_method__generic_is struct{ n int }

func (e flow_is_method__generic_is) Error() string {rt.P("fixture.go:57:37 flow_is_method__generic_is.Error")
	return "is"
}

func (e flow_is_method__generic_is) Is(t error) bool {rt.P("fixture.go:61:37 flow_is_method__generic_is.Is")
	return flow_is_method__generic_odd(e.n)
}

func flow_is_method__generic_odd(v any) bool {rt.P("fixture.go:65:6 flow_is_method__generic_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func flow_is_method__generic() {rt.P("fixture.go:75:6 flow_is_method__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:80:6 ctxGenI")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__generic_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

type flow_is_method__file_is struct{ n int }

func (e flow_is_method__file_is) Error() string {rt.P("fixture.go:97:34 flow_is_method__file_is.Error")
	return "is"
}

func (e flow_is_method__file_is) Is(t error) bool {rt.P("fixture.go:101:34 flow_is_method__file_is.Is")
	return flow_is_method__file_odd(e.n)
}

func flow_is_method__file_odd(v any) bool {rt.P("fixture.go:105:6 flow_is_method__file_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func flow_is_method__file() {rt.P("fixture.go:115:6 flow_is_method__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_is_method__pkg() {rt.P("fixture.go:120:6 flow_is_method__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

type flow_is_method__closure_is struct{ n int }

func (e flow_is_method__closure_is) Error() string {rt.P("fixture.go:127:37 flow_is_method__closure_is.Error")
	return "is"
}

func (e flow_is_method__closure_is) Is(t error) bool {rt.P("fixture.go:131:37 flow_is_method__closure_is.Is")
	return flow_is_method__closure_odd(e.n)
}

func flow_is_method__closure_odd(v any) bool {rt.P("fixture.go:135:6 flow_is_method__closure_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func flow_is_method__closure() {rt.P("fixture.go:145:6 flow_is_method__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:147:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		e := flow_is_method__closure_is{n: x}
		target := errors.New("target")
		ok := errors.Is(e, target)
		r := 0
		if ok {
			r = 1
		}
		sink(r)
	}
	ctxCl()
}

type flow_is_method__iface_is struct{ n int }

func (e flow_is_method__iface_is) Error() string {rt.P("fixture.go:165:35 flow_is_method__iface_is.Error")
	return "is"
}

func (e flow_is_method__iface_is) Is(t error) bool {rt.P("fixture.go:169:35 flow_is_method__iface_is.Is")
	return flow_is_method__iface_odd(e.n)
}

func flow_is_method__iface_odd(v any) bool {rt.P("fixture.go:173:6 flow_is_method__iface_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:187:17 ctxImplI.Run")
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__iface_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

func flow_is_method__iface() {rt.P("fixture.go:201:6 flow_is_method__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type flow_is_method__field_is struct{ n int }

func (e flow_is_method__field_is) Error() string {rt.P("fixture.go:209:35 flow_is_method__field_is.Error")
	return "is"
}

func (e flow_is_method__field_is) Is(t error) bool {rt.P("fixture.go:213:35 flow_is_method__field_is.Is")
	return flow_is_method__field_odd(e.n)
}

func flow_is_method__field_odd(v any) bool {rt.P("fixture.go:217:6 flow_is_method__field_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxBoxI struct{ f int }

func flow_is_method__field() {rt.P("fixture.go:229:6 flow_is_method__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__field_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

type flow_is_method__elem_is struct{ n int }

func (e flow_is_method__elem_is) Error() string {rt.P("fixture.go:249:34 flow_is_method__elem_is.Error")
	return "is"
}

func (e flow_is_method__elem_is) Is(t error) bool {rt.P("fixture.go:253:34 flow_is_method__elem_is.Is")
	return flow_is_method__elem_odd(e.n)
}

func flow_is_method__elem_odd(v any) bool {rt.P("fixture.go:257:6 flow_is_method__elem_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func flow_is_method__elem() {rt.P("fixture.go:267:6 flow_is_method__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__elem_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

type flow_is_method__ref_is struct{ n int }

func (e flow_is_method__ref_is) Error() string {rt.P("fixture.go:286:33 flow_is_method__ref_is.Error")
	return "is"
}

func (e flow_is_method__ref_is) Is(t error) bool {rt.P("fixture.go:290:33 flow_is_method__ref_is.Is")
	return flow_is_method__ref_odd(e.n)
}

func flow_is_method__ref_odd(v any) bool {rt.P("fixture.go:294:6 flow_is_method__ref_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:304:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_is_method__ref() {rt.P("fixture.go:308:6 flow_is_method__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__ref_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

type ctrl_1__call_is struct{ n int }

func (e ctrl_1__call_is) Error() string {rt.P("fixture.go:328:26 ctrl_1__call_is.Error")
	return "is"
}

func (e ctrl_1__call_is) Is(t error) bool {rt.P("fixture.go:332:26 ctrl_1__call_is.Is")
	return ctrl_1__call_odd(e.n)
}

func ctrl_1__call_odd(v any) bool {rt.P("fixture.go:336:6 ctrl_1__call_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:346:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__call_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:360:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_is struct{ n int }

func (e ctrl_1__generic_is) Error() string {rt.P("fixture.go:367:29 ctrl_1__generic_is.Error")
	return "is"
}

func (e ctrl_1__generic_is) Is(t error) bool {rt.P("fixture.go:371:29 ctrl_1__generic_is.Is")
	return ctrl_1__generic_odd(e.n)
}

func ctrl_1__generic_odd(v any) bool {rt.P("fixture.go:375:6 ctrl_1__generic_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctrl_1__generic() {rt.P("fixture.go:385:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:390:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__generic_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

type ctrl_1__file_is struct{ n int }

func (e ctrl_1__file_is) Error() string {rt.P("fixture.go:407:26 ctrl_1__file_is.Error")
	return "is"
}

func (e ctrl_1__file_is) Is(t error) bool {rt.P("fixture.go:411:26 ctrl_1__file_is.Is")
	return ctrl_1__file_odd(e.n)
}

func ctrl_1__file_odd(v any) bool {rt.P("fixture.go:415:6 ctrl_1__file_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctrl_1__file() {rt.P("fixture.go:425:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:430:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type ctrl_1__closure_is struct{ n int }

func (e ctrl_1__closure_is) Error() string {rt.P("fixture.go:437:29 ctrl_1__closure_is.Error")
	return "is"
}

func (e ctrl_1__closure_is) Is(t error) bool {rt.P("fixture.go:441:29 ctrl_1__closure_is.Is")
	return ctrl_1__closure_odd(e.n)
}

func ctrl_1__closure_odd(v any) bool {rt.P("fixture.go:445:6 ctrl_1__closure_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctrl_1__closure() {rt.P("fixture.go:455:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:457:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		e := ctrl_1__closure_is{n: x}
		target := errors.New("target")
		ok := errors.Is(e, target)
		r := 0
		if ok {
			r = 1
		}
		sink(r)
	}
	ctxCl()
}

type ctrl_1__iface_is struct{ n int }

func (e ctrl_1__iface_is) Error() string {rt.P("fixture.go:475:27 ctrl_1__iface_is.Error")
	return "is"
}

func (e ctrl_1__iface_is) Is(t error) bool {rt.P("fixture.go:479:27 ctrl_1__iface_is.Is")
	return ctrl_1__iface_odd(e.n)
}

func ctrl_1__iface_odd(v any) bool {rt.P("fixture.go:483:6 ctrl_1__iface_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:497:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__iface_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:511:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_is struct{ n int }

func (e ctrl_1__field_is) Error() string {rt.P("fixture.go:519:27 ctrl_1__field_is.Error")
	return "is"
}

func (e ctrl_1__field_is) Is(t error) bool {rt.P("fixture.go:523:27 ctrl_1__field_is.Is")
	return ctrl_1__field_odd(e.n)
}

func ctrl_1__field_odd(v any) bool {rt.P("fixture.go:527:6 ctrl_1__field_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:539:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__field_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

type ctrl_1__elem_is struct{ n int }

func (e ctrl_1__elem_is) Error() string {rt.P("fixture.go:559:26 ctrl_1__elem_is.Error")
	return "is"
}

func (e ctrl_1__elem_is) Is(t error) bool {rt.P("fixture.go:563:26 ctrl_1__elem_is.Is")
	return ctrl_1__elem_odd(e.n)
}

func ctrl_1__elem_odd(v any) bool {rt.P("fixture.go:567:6 ctrl_1__elem_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctrl_1__elem() {rt.P("fixture.go:577:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__elem_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

type ctrl_1__ref_is struct{ n int }

func (e ctrl_1__ref_is) Error() string {rt.P("fixture.go:596:25 ctrl_1__ref_is.Error")
	return "is"
}

func (e ctrl_1__ref_is) Is(t error) bool {rt.P("fixture.go:600:25 ctrl_1__ref_is.Is")
	return ctrl_1__ref_odd(e.n)
}

func ctrl_1__ref_odd(v any) bool {rt.P("fixture.go:604:6 ctrl_1__ref_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:614:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:618:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__ref_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_is_method__call": flow_is_method__call,
	"flow_is_method__generic": flow_is_method__generic,
	"flow_is_method__file": flow_is_method__file,
	"flow_is_method__pkg": flow_is_method__pkg,
	"flow_is_method__closure": flow_is_method__closure,
	"flow_is_method__iface": flow_is_method__iface,
	"flow_is_method__field": flow_is_method__field,
	"flow_is_method__elem": flow_is_method__elem,
	"flow_is_method__ref": flow_is_method__ref,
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
