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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:35:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__call_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:40:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__call_out(m)
	sink(r)
}

func flow_map_callback__call() {rt.P("fixture.go:47:6 flow_map_callback__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_map_callback__generic_str(v int) string {rt.P("fixture.go:52:6 flow_map_callback__generic_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__generic_out(m string) int {rt.P("fixture.go:63:6 flow_map_callback__generic_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func flow_map_callback__generic() {rt.P("fixture.go:72:6 flow_map_callback__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:77:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__generic_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:83:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__generic_out(m)
	sink(r)
}

func flow_map_callback__closure_str(v int) string {rt.P("fixture.go:90:6 flow_map_callback__closure_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__closure_out(m string) int {rt.P("fixture.go:101:6 flow_map_callback__closure_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func flow_map_callback__closure() {rt.P("fixture.go:110:6 flow_map_callback__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:112:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := flow_map_callback__closure_str(x)
		m := strings.Map(func(r rune) rune {rt.P("fixture.go:117:20 func-lit")
			return r + 1
		}, s)
		r := flow_map_callback__closure_out(m)
		sink(r)
	}
	ctxCl()
}

func flow_map_callback__iface_str(v int) string {rt.P("fixture.go:126:6 flow_map_callback__iface_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__iface_out(m string) int {rt.P("fixture.go:137:6 flow_map_callback__iface_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:150:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__iface_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:155:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__iface_out(m)
	sink(r)
}

func flow_map_callback__iface() {rt.P("fixture.go:162:6 flow_map_callback__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_map_callback__field_str(v int) string {rt.P("fixture.go:168:6 flow_map_callback__field_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__field_out(m string) int {rt.P("fixture.go:179:6 flow_map_callback__field_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxBoxE struct{ f int }

func flow_map_callback__field() {rt.P("fixture.go:190:6 flow_map_callback__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__field_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:199:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__field_out(m)
	sink(r)
}

func flow_map_callback__elem_str(v int) string {rt.P("fixture.go:206:6 flow_map_callback__elem_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__elem_out(m string) int {rt.P("fixture.go:217:6 flow_map_callback__elem_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func flow_map_callback__elem() {rt.P("fixture.go:226:6 flow_map_callback__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__elem_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:234:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__elem_out(m)
	sink(r)
}

func flow_map_callback__ref_str(v int) string {rt.P("fixture.go:241:6 flow_map_callback__ref_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__ref_out(m string) int {rt.P("fixture.go:252:6 flow_map_callback__ref_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:261:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_map_callback__ref() {rt.P("fixture.go:265:6 flow_map_callback__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__ref_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:274:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__ref_out(m)
	sink(r)
}

func ctrl_1__call_str(v int) string {rt.P("fixture.go:281:6 ctrl_1__call_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__call_out(m string) int {rt.P("fixture.go:292:6 ctrl_1__call_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:301:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__call_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:306:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__call_out(m)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:313:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_str(v int) string {rt.P("fixture.go:318:6 ctrl_1__generic_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__generic_out(m string) int {rt.P("fixture.go:329:6 ctrl_1__generic_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:338:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:343:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__generic_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:349:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__generic_out(m)
	sink(r)
}

func ctrl_1__closure_str(v int) string {rt.P("fixture.go:356:6 ctrl_1__closure_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__closure_out(m string) int {rt.P("fixture.go:367:6 ctrl_1__closure_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:376:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:378:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := ctrl_1__closure_str(x)
		m := strings.Map(func(r rune) rune {rt.P("fixture.go:383:20 func-lit")
			return r + 1
		}, s)
		r := ctrl_1__closure_out(m)
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_str(v int) string {rt.P("fixture.go:392:6 ctrl_1__iface_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__iface_out(m string) int {rt.P("fixture.go:403:6 ctrl_1__iface_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:416:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__iface_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:421:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__iface_out(m)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:428:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_str(v int) string {rt.P("fixture.go:434:6 ctrl_1__field_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__field_out(m string) int {rt.P("fixture.go:445:6 ctrl_1__field_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:456:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__field_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:465:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__field_out(m)
	sink(r)
}

func ctrl_1__elem_str(v int) string {rt.P("fixture.go:472:6 ctrl_1__elem_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__elem_out(m string) int {rt.P("fixture.go:483:6 ctrl_1__elem_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctrl_1__elem() {rt.P("fixture.go:492:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__elem_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:500:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__elem_out(m)
	sink(r)
}

func ctrl_1__ref_str(v int) string {rt.P("fixture.go:507:6 ctrl_1__ref_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__ref_out(m string) int {rt.P("fixture.go:518:6 ctrl_1__ref_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:527:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:531:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__ref_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:540:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__ref_out(m)
	sink(r)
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
