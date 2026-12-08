package main

import (
	"strings"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/strings-map/carrier"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_map_callback__call_str(v int) string {rt.P("fixture.go:16:6 flow_map_callback__call_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__call_out(m string) int {rt.P("fixture.go:27:6 flow_map_callback__call_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:36:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__call_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:41:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__call_out(m)
	return r
}

func flow_map_callback__call() {rt.P("fixture.go:48:6 flow_map_callback__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_map_callback__generic_str(v int) string {rt.P("fixture.go:54:6 flow_map_callback__generic_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__generic_out(m string) int {rt.P("fixture.go:65:6 flow_map_callback__generic_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func flow_map_callback__generic() {rt.P("fixture.go:74:6 flow_map_callback__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:80:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__generic_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:86:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__generic_out(m)
	return r
}

func flow_map_callback__file_str(v int) string {rt.P("fixture.go:93:6 flow_map_callback__file_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__file_out(m string) int {rt.P("fixture.go:104:6 flow_map_callback__file_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func flow_map_callback__file() {rt.P("fixture.go:113:6 flow_map_callback__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_map_callback__pkg() {rt.P("fixture.go:119:6 flow_map_callback__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_map_callback__closure_str(v int) string {rt.P("fixture.go:125:6 flow_map_callback__closure_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__closure_out(m string) int {rt.P("fixture.go:136:6 flow_map_callback__closure_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func flow_map_callback__closure() {rt.P("fixture.go:145:6 flow_map_callback__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:147:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := flow_map_callback__closure_str(x)
		m := strings.Map(func(r rune) rune {rt.P("fixture.go:152:20 func-lit")
			return r + 1
		}, s)
		r := flow_map_callback__closure_out(m)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_map_callback__iface_str(v int) string {rt.P("fixture.go:162:6 flow_map_callback__iface_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__iface_out(m string) int {rt.P("fixture.go:173:6 flow_map_callback__iface_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:186:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__iface_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:191:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__iface_out(m)
	return r
}

func flow_map_callback__iface() {rt.P("fixture.go:198:6 flow_map_callback__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_map_callback__field_str(v int) string {rt.P("fixture.go:205:6 flow_map_callback__field_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__field_out(m string) int {rt.P("fixture.go:216:6 flow_map_callback__field_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:227:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__field_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:232:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__field_out(m)
	ctxB.f = r
}

func flow_map_callback__field() {rt.P("fixture.go:239:6 flow_map_callback__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_map_callback__elem_str(v int) string {rt.P("fixture.go:247:6 flow_map_callback__elem_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__elem_out(m string) int {rt.P("fixture.go:258:6 flow_map_callback__elem_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:267:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__elem_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:272:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__elem_out(m)
	return []int{r}
}

func flow_map_callback__elem() {rt.P("fixture.go:279:6 flow_map_callback__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_map_callback__ref_str(v int) string {rt.P("fixture.go:286:6 flow_map_callback__ref_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__ref_out(m string) int {rt.P("fixture.go:297:6 flow_map_callback__ref_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:306:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__ref_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:311:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__ref_out(m)
	*ctxO = r
}

func flow_map_callback__ref() {rt.P("fixture.go:318:6 flow_map_callback__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_str(v int) string {rt.P("fixture.go:326:6 ctrl_1__call_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__call_out(m string) int {rt.P("fixture.go:337:6 ctrl_1__call_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:346:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__call_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:351:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__call_out(m)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:358:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_str(v int) string {rt.P("fixture.go:364:6 ctrl_1__generic_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__generic_out(m string) int {rt.P("fixture.go:375:6 ctrl_1__generic_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:384:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:390:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__generic_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:396:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__generic_out(m)
	return r
}

func ctrl_1__file_str(v int) string {rt.P("fixture.go:403:6 ctrl_1__file_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__file_out(m string) int {rt.P("fixture.go:414:6 ctrl_1__file_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctrl_1__file() {rt.P("fixture.go:423:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:429:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure_str(v int) string {rt.P("fixture.go:435:6 ctrl_1__closure_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__closure_out(m string) int {rt.P("fixture.go:446:6 ctrl_1__closure_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:455:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:457:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := ctrl_1__closure_str(x)
		m := strings.Map(func(r rune) rune {rt.P("fixture.go:462:20 func-lit")
			return r + 1
		}, s)
		r := ctrl_1__closure_out(m)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_str(v int) string {rt.P("fixture.go:472:6 ctrl_1__iface_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__iface_out(m string) int {rt.P("fixture.go:483:6 ctrl_1__iface_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:496:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__iface_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:501:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__iface_out(m)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:508:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_str(v int) string {rt.P("fixture.go:515:6 ctrl_1__field_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__field_out(m string) int {rt.P("fixture.go:526:6 ctrl_1__field_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:537:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__field_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:542:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__field_out(m)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:549:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_str(v int) string {rt.P("fixture.go:557:6 ctrl_1__elem_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__elem_out(m string) int {rt.P("fixture.go:568:6 ctrl_1__elem_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:577:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__elem_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:582:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__elem_out(m)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:589:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_str(v int) string {rt.P("fixture.go:596:6 ctrl_1__ref_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__ref_out(m string) int {rt.P("fixture.go:607:6 ctrl_1__ref_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:616:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__ref_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:621:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__ref_out(m)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:628:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_map_callback__call": flow_map_callback__call,
	"flow_map_callback__generic": flow_map_callback__generic,
	"flow_map_callback__file": flow_map_callback__file,
	"flow_map_callback__pkg": flow_map_callback__pkg,
	"flow_map_callback__closure": flow_map_callback__closure,
	"flow_map_callback__iface": flow_map_callback__iface,
	"flow_map_callback__field": flow_map_callback__field,
	"flow_map_callback__elem": flow_map_callback__elem,
	"flow_map_callback__ref": flow_map_callback__ref,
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
