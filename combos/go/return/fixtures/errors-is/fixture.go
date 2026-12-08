package main

import (
	"errors"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/errors-is/carrier"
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

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:36:6 ctxCallI")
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
	return r
}

func flow_is_method__call() {rt.P("fixture.go:50:6 flow_is_method__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

type flow_is_method__generic_is struct{ n int }

func (e flow_is_method__generic_is) Error() string {rt.P("fixture.go:58:37 flow_is_method__generic_is.Error")
	return "is"
}

func (e flow_is_method__generic_is) Is(t error) bool {rt.P("fixture.go:62:37 flow_is_method__generic_is.Is")
	return flow_is_method__generic_odd(e.n)
}

func flow_is_method__generic_odd(v any) bool {rt.P("fixture.go:66:6 flow_is_method__generic_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func flow_is_method__generic() {rt.P("fixture.go:76:6 flow_is_method__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:82:6 ctxGenI")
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
	return r
}

type flow_is_method__file_is struct{ n int }

func (e flow_is_method__file_is) Error() string {rt.P("fixture.go:99:34 flow_is_method__file_is.Error")
	return "is"
}

func (e flow_is_method__file_is) Is(t error) bool {rt.P("fixture.go:103:34 flow_is_method__file_is.Is")
	return flow_is_method__file_odd(e.n)
}

func flow_is_method__file_odd(v any) bool {rt.P("fixture.go:107:6 flow_is_method__file_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func flow_is_method__file() {rt.P("fixture.go:117:6 flow_is_method__file")
	ctxS := source()
	ctxR := ctxFileI(ctxS)
	sink(ctxR)
}

func flow_is_method__pkg() {rt.P("fixture.go:123:6 flow_is_method__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgI(ctxS)
	sink(ctxR)
}

type flow_is_method__closure_is struct{ n int }

func (e flow_is_method__closure_is) Error() string {rt.P("fixture.go:131:37 flow_is_method__closure_is.Error")
	return "is"
}

func (e flow_is_method__closure_is) Is(t error) bool {rt.P("fixture.go:135:37 flow_is_method__closure_is.Is")
	return flow_is_method__closure_odd(e.n)
}

func flow_is_method__closure_odd(v any) bool {rt.P("fixture.go:139:6 flow_is_method__closure_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func flow_is_method__closure() {rt.P("fixture.go:149:6 flow_is_method__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:151:11 func-lit")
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
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flow_is_method__iface_is struct{ n int }

func (e flow_is_method__iface_is) Error() string {rt.P("fixture.go:170:35 flow_is_method__iface_is.Error")
	return "is"
}

func (e flow_is_method__iface_is) Is(t error) bool {rt.P("fixture.go:174:35 flow_is_method__iface_is.Is")
	return flow_is_method__iface_odd(e.n)
}

func flow_is_method__iface_odd(v any) bool {rt.P("fixture.go:178:6 flow_is_method__iface_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:192:17 ctxImplI.Run")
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
	return r
}

func flow_is_method__iface() {rt.P("fixture.go:206:6 flow_is_method__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_is_method__field_is struct{ n int }

func (e flow_is_method__field_is) Error() string {rt.P("fixture.go:215:35 flow_is_method__field_is.Error")
	return "is"
}

func (e flow_is_method__field_is) Is(t error) bool {rt.P("fixture.go:219:35 flow_is_method__field_is.Is")
	return flow_is_method__field_odd(e.n)
}

func flow_is_method__field_odd(v any) bool {rt.P("fixture.go:223:6 flow_is_method__field_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:235:22 ctxBoxI.Run")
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
	ctxB.f = r
}

func flow_is_method__field() {rt.P("fixture.go:249:6 flow_is_method__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_is_method__elem_is struct{ n int }

func (e flow_is_method__elem_is) Error() string {rt.P("fixture.go:259:34 flow_is_method__elem_is.Error")
	return "is"
}

func (e flow_is_method__elem_is) Is(t error) bool {rt.P("fixture.go:263:34 flow_is_method__elem_is.Is")
	return flow_is_method__elem_odd(e.n)
}

func flow_is_method__elem_odd(v any) bool {rt.P("fixture.go:267:6 flow_is_method__elem_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:277:6 ctxElemI")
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
	return []int{r}
}

func flow_is_method__elem() {rt.P("fixture.go:291:6 flow_is_method__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_is_method__ref_is struct{ n int }

func (e flow_is_method__ref_is) Error() string {rt.P("fixture.go:300:33 flow_is_method__ref_is.Error")
	return "is"
}

func (e flow_is_method__ref_is) Is(t error) bool {rt.P("fixture.go:304:33 flow_is_method__ref_is.Is")
	return flow_is_method__ref_odd(e.n)
}

func flow_is_method__ref_odd(v any) bool {rt.P("fixture.go:308:6 flow_is_method__ref_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:318:6 ctxOutI")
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
	*ctxO = r
}

func flow_is_method__ref() {rt.P("fixture.go:332:6 flow_is_method__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_is struct{ n int }

func (e ctrl_1__call_is) Error() string {rt.P("fixture.go:342:26 ctrl_1__call_is.Error")
	return "is"
}

func (e ctrl_1__call_is) Is(t error) bool {rt.P("fixture.go:346:26 ctrl_1__call_is.Is")
	return ctrl_1__call_odd(e.n)
}

func ctrl_1__call_odd(v any) bool {rt.P("fixture.go:350:6 ctrl_1__call_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:360:6 ctxCallC")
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
	return r
}

func ctrl_1__call() {rt.P("fixture.go:374:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_is struct{ n int }

func (e ctrl_1__generic_is) Error() string {rt.P("fixture.go:382:29 ctrl_1__generic_is.Error")
	return "is"
}

func (e ctrl_1__generic_is) Is(t error) bool {rt.P("fixture.go:386:29 ctrl_1__generic_is.Is")
	return ctrl_1__generic_odd(e.n)
}

func ctrl_1__generic_odd(v any) bool {rt.P("fixture.go:390:6 ctrl_1__generic_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctrl_1__generic() {rt.P("fixture.go:400:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:406:6 ctxGenC")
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
	return r
}

type ctrl_1__file_is struct{ n int }

func (e ctrl_1__file_is) Error() string {rt.P("fixture.go:423:26 ctrl_1__file_is.Error")
	return "is"
}

func (e ctrl_1__file_is) Is(t error) bool {rt.P("fixture.go:427:26 ctrl_1__file_is.Is")
	return ctrl_1__file_odd(e.n)
}

func ctrl_1__file_odd(v any) bool {rt.P("fixture.go:431:6 ctrl_1__file_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctrl_1__file() {rt.P("fixture.go:441:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:447:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type ctrl_1__closure_is struct{ n int }

func (e ctrl_1__closure_is) Error() string {rt.P("fixture.go:455:29 ctrl_1__closure_is.Error")
	return "is"
}

func (e ctrl_1__closure_is) Is(t error) bool {rt.P("fixture.go:459:29 ctrl_1__closure_is.Is")
	return ctrl_1__closure_odd(e.n)
}

func ctrl_1__closure_odd(v any) bool {rt.P("fixture.go:463:6 ctrl_1__closure_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctrl_1__closure() {rt.P("fixture.go:473:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:475:11 func-lit")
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
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctrl_1__iface_is struct{ n int }

func (e ctrl_1__iface_is) Error() string {rt.P("fixture.go:494:27 ctrl_1__iface_is.Error")
	return "is"
}

func (e ctrl_1__iface_is) Is(t error) bool {rt.P("fixture.go:498:27 ctrl_1__iface_is.Is")
	return ctrl_1__iface_odd(e.n)
}

func ctrl_1__iface_odd(v any) bool {rt.P("fixture.go:502:6 ctrl_1__iface_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:516:17 ctxImplC.Run")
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
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:530:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_is struct{ n int }

func (e ctrl_1__field_is) Error() string {rt.P("fixture.go:539:27 ctrl_1__field_is.Error")
	return "is"
}

func (e ctrl_1__field_is) Is(t error) bool {rt.P("fixture.go:543:27 ctrl_1__field_is.Is")
	return ctrl_1__field_odd(e.n)
}

func ctrl_1__field_odd(v any) bool {rt.P("fixture.go:547:6 ctrl_1__field_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:559:22 ctxBoxC.Run")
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
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:573:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_is struct{ n int }

func (e ctrl_1__elem_is) Error() string {rt.P("fixture.go:583:26 ctrl_1__elem_is.Error")
	return "is"
}

func (e ctrl_1__elem_is) Is(t error) bool {rt.P("fixture.go:587:26 ctrl_1__elem_is.Is")
	return ctrl_1__elem_odd(e.n)
}

func ctrl_1__elem_odd(v any) bool {rt.P("fixture.go:591:6 ctrl_1__elem_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:601:6 ctxElemC")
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
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:615:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_is struct{ n int }

func (e ctrl_1__ref_is) Error() string {rt.P("fixture.go:624:25 ctrl_1__ref_is.Error")
	return "is"
}

func (e ctrl_1__ref_is) Is(t error) bool {rt.P("fixture.go:628:25 ctrl_1__ref_is.Is")
	return ctrl_1__ref_odd(e.n)
}

func ctrl_1__ref_odd(v any) bool {rt.P("fixture.go:632:6 ctrl_1__ref_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:642:6 ctxOutC")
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
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:656:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
