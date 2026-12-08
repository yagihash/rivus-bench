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

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:35:6 ctxCallI")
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

func flow_is_method__call() {rt.P("fixture.go:49:6 flow_is_method__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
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
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:81:6 ctxGenI")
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

type flow_is_method__closure_is struct{ n int }

func (e flow_is_method__closure_is) Error() string {rt.P("fixture.go:98:37 flow_is_method__closure_is.Error")
	return "is"
}

func (e flow_is_method__closure_is) Is(t error) bool {rt.P("fixture.go:102:37 flow_is_method__closure_is.Is")
	return flow_is_method__closure_odd(e.n)
}

func flow_is_method__closure_odd(v any) bool {rt.P("fixture.go:106:6 flow_is_method__closure_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func flow_is_method__closure() {rt.P("fixture.go:116:6 flow_is_method__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:118:11 func-lit")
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

func (e flow_is_method__iface_is) Error() string {rt.P("fixture.go:137:35 flow_is_method__iface_is.Error")
	return "is"
}

func (e flow_is_method__iface_is) Is(t error) bool {rt.P("fixture.go:141:35 flow_is_method__iface_is.Is")
	return flow_is_method__iface_odd(e.n)
}

func flow_is_method__iface_odd(v any) bool {rt.P("fixture.go:145:6 flow_is_method__iface_odd")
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

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:159:17 ctxImplI.Run")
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

func flow_is_method__iface() {rt.P("fixture.go:173:6 flow_is_method__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_is_method__field_is struct{ n int }

func (e flow_is_method__field_is) Error() string {rt.P("fixture.go:182:35 flow_is_method__field_is.Error")
	return "is"
}

func (e flow_is_method__field_is) Is(t error) bool {rt.P("fixture.go:186:35 flow_is_method__field_is.Is")
	return flow_is_method__field_odd(e.n)
}

func flow_is_method__field_odd(v any) bool {rt.P("fixture.go:190:6 flow_is_method__field_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:202:22 ctxBoxI.Run")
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

func flow_is_method__field() {rt.P("fixture.go:216:6 flow_is_method__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_is_method__elem_is struct{ n int }

func (e flow_is_method__elem_is) Error() string {rt.P("fixture.go:226:34 flow_is_method__elem_is.Error")
	return "is"
}

func (e flow_is_method__elem_is) Is(t error) bool {rt.P("fixture.go:230:34 flow_is_method__elem_is.Is")
	return flow_is_method__elem_odd(e.n)
}

func flow_is_method__elem_odd(v any) bool {rt.P("fixture.go:234:6 flow_is_method__elem_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:244:6 ctxElemI")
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

func flow_is_method__elem() {rt.P("fixture.go:258:6 flow_is_method__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_is_method__ref_is struct{ n int }

func (e flow_is_method__ref_is) Error() string {rt.P("fixture.go:267:33 flow_is_method__ref_is.Error")
	return "is"
}

func (e flow_is_method__ref_is) Is(t error) bool {rt.P("fixture.go:271:33 flow_is_method__ref_is.Is")
	return flow_is_method__ref_odd(e.n)
}

func flow_is_method__ref_odd(v any) bool {rt.P("fixture.go:275:6 flow_is_method__ref_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:285:6 ctxOutI")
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

func flow_is_method__ref() {rt.P("fixture.go:299:6 flow_is_method__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_is struct{ n int }

func (e ctrl_1__call_is) Error() string {rt.P("fixture.go:309:26 ctrl_1__call_is.Error")
	return "is"
}

func (e ctrl_1__call_is) Is(t error) bool {rt.P("fixture.go:313:26 ctrl_1__call_is.Is")
	return ctrl_1__call_odd(e.n)
}

func ctrl_1__call_odd(v any) bool {rt.P("fixture.go:317:6 ctrl_1__call_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:327:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:341:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_is struct{ n int }

func (e ctrl_1__generic_is) Error() string {rt.P("fixture.go:349:29 ctrl_1__generic_is.Error")
	return "is"
}

func (e ctrl_1__generic_is) Is(t error) bool {rt.P("fixture.go:353:29 ctrl_1__generic_is.Is")
	return ctrl_1__generic_odd(e.n)
}

func ctrl_1__generic_odd(v any) bool {rt.P("fixture.go:357:6 ctrl_1__generic_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctrl_1__generic() {rt.P("fixture.go:367:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:373:6 ctxGenC")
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

type ctrl_1__closure_is struct{ n int }

func (e ctrl_1__closure_is) Error() string {rt.P("fixture.go:390:29 ctrl_1__closure_is.Error")
	return "is"
}

func (e ctrl_1__closure_is) Is(t error) bool {rt.P("fixture.go:394:29 ctrl_1__closure_is.Is")
	return ctrl_1__closure_odd(e.n)
}

func ctrl_1__closure_odd(v any) bool {rt.P("fixture.go:398:6 ctrl_1__closure_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctrl_1__closure() {rt.P("fixture.go:408:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:410:11 func-lit")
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

func (e ctrl_1__iface_is) Error() string {rt.P("fixture.go:429:27 ctrl_1__iface_is.Error")
	return "is"
}

func (e ctrl_1__iface_is) Is(t error) bool {rt.P("fixture.go:433:27 ctrl_1__iface_is.Is")
	return ctrl_1__iface_odd(e.n)
}

func ctrl_1__iface_odd(v any) bool {rt.P("fixture.go:437:6 ctrl_1__iface_odd")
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

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:451:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:465:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_is struct{ n int }

func (e ctrl_1__field_is) Error() string {rt.P("fixture.go:474:27 ctrl_1__field_is.Error")
	return "is"
}

func (e ctrl_1__field_is) Is(t error) bool {rt.P("fixture.go:478:27 ctrl_1__field_is.Is")
	return ctrl_1__field_odd(e.n)
}

func ctrl_1__field_odd(v any) bool {rt.P("fixture.go:482:6 ctrl_1__field_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:494:22 ctxBoxC.Run")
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

func ctrl_1__field() {rt.P("fixture.go:508:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_is struct{ n int }

func (e ctrl_1__elem_is) Error() string {rt.P("fixture.go:518:26 ctrl_1__elem_is.Error")
	return "is"
}

func (e ctrl_1__elem_is) Is(t error) bool {rt.P("fixture.go:522:26 ctrl_1__elem_is.Is")
	return ctrl_1__elem_odd(e.n)
}

func ctrl_1__elem_odd(v any) bool {rt.P("fixture.go:526:6 ctrl_1__elem_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:536:6 ctxElemC")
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

func ctrl_1__elem() {rt.P("fixture.go:550:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_is struct{ n int }

func (e ctrl_1__ref_is) Error() string {rt.P("fixture.go:559:25 ctrl_1__ref_is.Error")
	return "is"
}

func (e ctrl_1__ref_is) Is(t error) bool {rt.P("fixture.go:563:25 ctrl_1__ref_is.Is")
	return ctrl_1__ref_odd(e.n)
}

func ctrl_1__ref_odd(v any) bool {rt.P("fixture.go:567:6 ctrl_1__ref_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:577:6 ctxOutC")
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

func ctrl_1__ref() {rt.P("fixture.go:591:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
