package main

import (
	"errors"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_is_method__call_is struct{ n int }

func (e flow_is_method__call_is) Error() string {rt.P("fixture.go:17:34 flow_is_method__call_is.Error")
	return "is"
}

func (e flow_is_method__call_is) Is(t error) bool {rt.P("fixture.go:21:34 flow_is_method__call_is.Is")
	return flow_is_method__call_odd(e.n)
}

func flow_is_method__call_odd(v any) bool {rt.P("fixture.go:25:6 flow_is_method__call_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:35:6 ctxCallI")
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

func flow_is_method__call() {rt.P("fixture.go:49:6 flow_is_method__call")
	ctxS := source()
	ctxCallI(ctxS)
}

type flow_is_method__generic_is struct{ n int }

func (e flow_is_method__generic_is) Error() string {rt.P("fixture.go:56:37 flow_is_method__generic_is.Error")
	return "is"
}

func (e flow_is_method__generic_is) Is(t error) bool {rt.P("fixture.go:60:37 flow_is_method__generic_is.Is")
	return flow_is_method__generic_odd(e.n)
}

func flow_is_method__generic_odd(v any) bool {rt.P("fixture.go:64:6 flow_is_method__generic_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func flow_is_method__generic() {rt.P("fixture.go:74:6 flow_is_method__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:79:6 ctxGenI")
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

type flow_is_method__closure_is struct{ n int }

func (e flow_is_method__closure_is) Error() string {rt.P("fixture.go:96:37 flow_is_method__closure_is.Error")
	return "is"
}

func (e flow_is_method__closure_is) Is(t error) bool {rt.P("fixture.go:100:37 flow_is_method__closure_is.Is")
	return flow_is_method__closure_odd(e.n)
}

func flow_is_method__closure_odd(v any) bool {rt.P("fixture.go:104:6 flow_is_method__closure_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func flow_is_method__closure() {rt.P("fixture.go:114:6 flow_is_method__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:116:11 func-lit")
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

func (e flow_is_method__iface_is) Error() string {rt.P("fixture.go:134:35 flow_is_method__iface_is.Error")
	return "is"
}

func (e flow_is_method__iface_is) Is(t error) bool {rt.P("fixture.go:138:35 flow_is_method__iface_is.Is")
	return flow_is_method__iface_odd(e.n)
}

func flow_is_method__iface_odd(v any) bool {rt.P("fixture.go:142:6 flow_is_method__iface_odd")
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

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:156:17 ctxImplI.Run")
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

func flow_is_method__iface() {rt.P("fixture.go:170:6 flow_is_method__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type flow_is_method__field_is struct{ n int }

func (e flow_is_method__field_is) Error() string {rt.P("fixture.go:178:35 flow_is_method__field_is.Error")
	return "is"
}

func (e flow_is_method__field_is) Is(t error) bool {rt.P("fixture.go:182:35 flow_is_method__field_is.Is")
	return flow_is_method__field_odd(e.n)
}

func flow_is_method__field_odd(v any) bool {rt.P("fixture.go:186:6 flow_is_method__field_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxBoxI struct{ f int }

func flow_is_method__field() {rt.P("fixture.go:198:6 flow_is_method__field")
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

func (e flow_is_method__elem_is) Error() string {rt.P("fixture.go:218:34 flow_is_method__elem_is.Error")
	return "is"
}

func (e flow_is_method__elem_is) Is(t error) bool {rt.P("fixture.go:222:34 flow_is_method__elem_is.Is")
	return flow_is_method__elem_odd(e.n)
}

func flow_is_method__elem_odd(v any) bool {rt.P("fixture.go:226:6 flow_is_method__elem_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func flow_is_method__elem() {rt.P("fixture.go:236:6 flow_is_method__elem")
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

func (e flow_is_method__ref_is) Error() string {rt.P("fixture.go:255:33 flow_is_method__ref_is.Error")
	return "is"
}

func (e flow_is_method__ref_is) Is(t error) bool {rt.P("fixture.go:259:33 flow_is_method__ref_is.Is")
	return flow_is_method__ref_odd(e.n)
}

func flow_is_method__ref_odd(v any) bool {rt.P("fixture.go:263:6 flow_is_method__ref_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:273:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_is_method__ref() {rt.P("fixture.go:277:6 flow_is_method__ref")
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

func (e ctrl_1__call_is) Error() string {rt.P("fixture.go:297:26 ctrl_1__call_is.Error")
	return "is"
}

func (e ctrl_1__call_is) Is(t error) bool {rt.P("fixture.go:301:26 ctrl_1__call_is.Is")
	return ctrl_1__call_odd(e.n)
}

func ctrl_1__call_odd(v any) bool {rt.P("fixture.go:305:6 ctrl_1__call_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:315:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:329:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_is struct{ n int }

func (e ctrl_1__generic_is) Error() string {rt.P("fixture.go:336:29 ctrl_1__generic_is.Error")
	return "is"
}

func (e ctrl_1__generic_is) Is(t error) bool {rt.P("fixture.go:340:29 ctrl_1__generic_is.Is")
	return ctrl_1__generic_odd(e.n)
}

func ctrl_1__generic_odd(v any) bool {rt.P("fixture.go:344:6 ctrl_1__generic_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctrl_1__generic() {rt.P("fixture.go:354:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:359:6 ctxGenC")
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

type ctrl_1__closure_is struct{ n int }

func (e ctrl_1__closure_is) Error() string {rt.P("fixture.go:376:29 ctrl_1__closure_is.Error")
	return "is"
}

func (e ctrl_1__closure_is) Is(t error) bool {rt.P("fixture.go:380:29 ctrl_1__closure_is.Is")
	return ctrl_1__closure_odd(e.n)
}

func ctrl_1__closure_odd(v any) bool {rt.P("fixture.go:384:6 ctrl_1__closure_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctrl_1__closure() {rt.P("fixture.go:394:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:396:11 func-lit")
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

func (e ctrl_1__iface_is) Error() string {rt.P("fixture.go:414:27 ctrl_1__iface_is.Error")
	return "is"
}

func (e ctrl_1__iface_is) Is(t error) bool {rt.P("fixture.go:418:27 ctrl_1__iface_is.Is")
	return ctrl_1__iface_odd(e.n)
}

func ctrl_1__iface_odd(v any) bool {rt.P("fixture.go:422:6 ctrl_1__iface_odd")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:436:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:450:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_is struct{ n int }

func (e ctrl_1__field_is) Error() string {rt.P("fixture.go:458:27 ctrl_1__field_is.Error")
	return "is"
}

func (e ctrl_1__field_is) Is(t error) bool {rt.P("fixture.go:462:27 ctrl_1__field_is.Is")
	return ctrl_1__field_odd(e.n)
}

func ctrl_1__field_odd(v any) bool {rt.P("fixture.go:466:6 ctrl_1__field_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:478:6 ctrl_1__field")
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

func (e ctrl_1__elem_is) Error() string {rt.P("fixture.go:498:26 ctrl_1__elem_is.Error")
	return "is"
}

func (e ctrl_1__elem_is) Is(t error) bool {rt.P("fixture.go:502:26 ctrl_1__elem_is.Is")
	return ctrl_1__elem_odd(e.n)
}

func ctrl_1__elem_odd(v any) bool {rt.P("fixture.go:506:6 ctrl_1__elem_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctrl_1__elem() {rt.P("fixture.go:516:6 ctrl_1__elem")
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

func (e ctrl_1__ref_is) Error() string {rt.P("fixture.go:535:25 ctrl_1__ref_is.Error")
	return "is"
}

func (e ctrl_1__ref_is) Is(t error) bool {rt.P("fixture.go:539:25 ctrl_1__ref_is.Is")
	return ctrl_1__ref_odd(e.n)
}

func ctrl_1__ref_odd(v any) bool {rt.P("fixture.go:543:6 ctrl_1__ref_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:553:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:557:6 ctrl_1__ref")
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
	"flow_is_method__closure": flow_is_method__closure,
	"flow_is_method__iface": flow_is_method__iface,
	"flow_is_method__field": flow_is_method__field,
	"flow_is_method__elem": flow_is_method__elem,
	"flow_is_method__ref": flow_is_method__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
