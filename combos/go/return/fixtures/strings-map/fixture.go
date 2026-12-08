package main

import (
	"strings"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_map_callback__call_str(v int) string {rt.P("fixture.go:15:6 flow_map_callback__call_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__call_out(m string) int {rt.P("fixture.go:26:6 flow_map_callback__call_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:35:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__call_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:40:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__call_out(m)
	return r
}

func flow_map_callback__call() {rt.P("fixture.go:47:6 flow_map_callback__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_map_callback__generic_str(v int) string {rt.P("fixture.go:53:6 flow_map_callback__generic_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__generic_out(m string) int {rt.P("fixture.go:64:6 flow_map_callback__generic_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func flow_map_callback__generic() {rt.P("fixture.go:73:6 flow_map_callback__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:79:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__generic_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:85:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__generic_out(m)
	return r
}

func flow_map_callback__closure_str(v int) string {rt.P("fixture.go:92:6 flow_map_callback__closure_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__closure_out(m string) int {rt.P("fixture.go:103:6 flow_map_callback__closure_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func flow_map_callback__closure() {rt.P("fixture.go:112:6 flow_map_callback__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:114:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := flow_map_callback__closure_str(x)
		m := strings.Map(func(r rune) rune {rt.P("fixture.go:119:20 func-lit")
			return r + 1
		}, s)
		r := flow_map_callback__closure_out(m)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_map_callback__iface_str(v int) string {rt.P("fixture.go:129:6 flow_map_callback__iface_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__iface_out(m string) int {rt.P("fixture.go:140:6 flow_map_callback__iface_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:153:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__iface_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:158:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__iface_out(m)
	return r
}

func flow_map_callback__iface() {rt.P("fixture.go:165:6 flow_map_callback__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_map_callback__field_str(v int) string {rt.P("fixture.go:172:6 flow_map_callback__field_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__field_out(m string) int {rt.P("fixture.go:183:6 flow_map_callback__field_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:194:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__field_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:199:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__field_out(m)
	ctxB.f = r
}

func flow_map_callback__field() {rt.P("fixture.go:206:6 flow_map_callback__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_map_callback__elem_str(v int) string {rt.P("fixture.go:214:6 flow_map_callback__elem_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__elem_out(m string) int {rt.P("fixture.go:225:6 flow_map_callback__elem_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:234:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__elem_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:239:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__elem_out(m)
	return []int{r}
}

func flow_map_callback__elem() {rt.P("fixture.go:246:6 flow_map_callback__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_map_callback__ref_str(v int) string {rt.P("fixture.go:253:6 flow_map_callback__ref_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__ref_out(m string) int {rt.P("fixture.go:264:6 flow_map_callback__ref_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:273:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__ref_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:278:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__ref_out(m)
	*ctxO = r
}

func flow_map_callback__ref() {rt.P("fixture.go:285:6 flow_map_callback__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_str(v int) string {rt.P("fixture.go:293:6 ctrl_1__call_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__call_out(m string) int {rt.P("fixture.go:304:6 ctrl_1__call_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:313:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__call_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:318:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__call_out(m)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:325:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_str(v int) string {rt.P("fixture.go:331:6 ctrl_1__generic_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__generic_out(m string) int {rt.P("fixture.go:342:6 ctrl_1__generic_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:351:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:357:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__generic_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:363:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__generic_out(m)
	return r
}

func ctrl_1__closure_str(v int) string {rt.P("fixture.go:370:6 ctrl_1__closure_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__closure_out(m string) int {rt.P("fixture.go:381:6 ctrl_1__closure_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:390:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:392:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := ctrl_1__closure_str(x)
		m := strings.Map(func(r rune) rune {rt.P("fixture.go:397:20 func-lit")
			return r + 1
		}, s)
		r := ctrl_1__closure_out(m)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_str(v int) string {rt.P("fixture.go:407:6 ctrl_1__iface_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__iface_out(m string) int {rt.P("fixture.go:418:6 ctrl_1__iface_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:431:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__iface_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:436:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__iface_out(m)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:443:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_str(v int) string {rt.P("fixture.go:450:6 ctrl_1__field_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__field_out(m string) int {rt.P("fixture.go:461:6 ctrl_1__field_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:472:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__field_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:477:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__field_out(m)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:484:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_str(v int) string {rt.P("fixture.go:492:6 ctrl_1__elem_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__elem_out(m string) int {rt.P("fixture.go:503:6 ctrl_1__elem_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:512:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__elem_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:517:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__elem_out(m)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:524:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_str(v int) string {rt.P("fixture.go:531:6 ctrl_1__ref_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__ref_out(m string) int {rt.P("fixture.go:542:6 ctrl_1__ref_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:551:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__ref_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:556:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__ref_out(m)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:563:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_map_callback__call": flow_map_callback__call,
	"flow_map_callback__generic": flow_map_callback__generic,
	"flow_map_callback__closure": flow_map_callback__closure,
	"flow_map_callback__iface": flow_map_callback__iface,
	"flow_map_callback__field": flow_map_callback__field,
	"flow_map_callback__elem": flow_map_callback__elem,
	"flow_map_callback__ref": flow_map_callback__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
