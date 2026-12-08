package main

import (
	"strings"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/strings-map/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:36:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__call_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:41:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__call_out(m)
	sink(r)
}

func flow_map_callback__call() {rt.P("fixture.go:48:6 flow_map_callback__call")
	ctxS := source()
	ctxCallE(ctxS)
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
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:78:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__generic_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:84:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__generic_out(m)
	sink(r)
}

func flow_map_callback__file_str(v int) string {rt.P("fixture.go:91:6 flow_map_callback__file_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__file_out(m string) int {rt.P("fixture.go:102:6 flow_map_callback__file_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func flow_map_callback__file() {rt.P("fixture.go:111:6 flow_map_callback__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_map_callback__pkg() {rt.P("fixture.go:116:6 flow_map_callback__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_map_callback__closure_str(v int) string {rt.P("fixture.go:121:6 flow_map_callback__closure_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__closure_out(m string) int {rt.P("fixture.go:132:6 flow_map_callback__closure_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func flow_map_callback__closure() {rt.P("fixture.go:141:6 flow_map_callback__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:143:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := flow_map_callback__closure_str(x)
		m := strings.Map(func(r rune) rune {rt.P("fixture.go:148:20 func-lit")
			return r + 1
		}, s)
		r := flow_map_callback__closure_out(m)
		sink(r)
	}
	ctxCl()
}

func flow_map_callback__iface_str(v int) string {rt.P("fixture.go:157:6 flow_map_callback__iface_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__iface_out(m string) int {rt.P("fixture.go:168:6 flow_map_callback__iface_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:181:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__iface_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:186:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__iface_out(m)
	sink(r)
}

func flow_map_callback__iface() {rt.P("fixture.go:193:6 flow_map_callback__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_map_callback__field_str(v int) string {rt.P("fixture.go:199:6 flow_map_callback__field_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__field_out(m string) int {rt.P("fixture.go:210:6 flow_map_callback__field_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxBoxE struct{ f int }

func flow_map_callback__field() {rt.P("fixture.go:221:6 flow_map_callback__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__field_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:230:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__field_out(m)
	sink(r)
}

func flow_map_callback__elem_str(v int) string {rt.P("fixture.go:237:6 flow_map_callback__elem_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__elem_out(m string) int {rt.P("fixture.go:248:6 flow_map_callback__elem_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func flow_map_callback__elem() {rt.P("fixture.go:257:6 flow_map_callback__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__elem_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:265:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__elem_out(m)
	sink(r)
}

func flow_map_callback__ref_str(v int) string {rt.P("fixture.go:272:6 flow_map_callback__ref_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__ref_out(m string) int {rt.P("fixture.go:283:6 flow_map_callback__ref_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:292:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_map_callback__ref() {rt.P("fixture.go:296:6 flow_map_callback__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__ref_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:305:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__ref_out(m)
	sink(r)
}

func ctrl_1__call_str(v int) string {rt.P("fixture.go:312:6 ctrl_1__call_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__call_out(m string) int {rt.P("fixture.go:323:6 ctrl_1__call_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:332:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__call_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:337:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__call_out(m)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:344:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_str(v int) string {rt.P("fixture.go:349:6 ctrl_1__generic_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__generic_out(m string) int {rt.P("fixture.go:360:6 ctrl_1__generic_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctrl_1__generic() {rt.P("fixture.go:369:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:374:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__generic_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:380:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__generic_out(m)
	sink(r)
}

func ctrl_1__file_str(v int) string {rt.P("fixture.go:387:6 ctrl_1__file_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__file_out(m string) int {rt.P("fixture.go:398:6 ctrl_1__file_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctrl_1__file() {rt.P("fixture.go:407:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:412:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_str(v int) string {rt.P("fixture.go:417:6 ctrl_1__closure_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__closure_out(m string) int {rt.P("fixture.go:428:6 ctrl_1__closure_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctrl_1__closure() {rt.P("fixture.go:437:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:439:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := ctrl_1__closure_str(x)
		m := strings.Map(func(r rune) rune {rt.P("fixture.go:444:20 func-lit")
			return r + 1
		}, s)
		r := ctrl_1__closure_out(m)
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_str(v int) string {rt.P("fixture.go:453:6 ctrl_1__iface_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__iface_out(m string) int {rt.P("fixture.go:464:6 ctrl_1__iface_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:477:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__iface_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:482:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__iface_out(m)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:489:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_str(v int) string {rt.P("fixture.go:495:6 ctrl_1__field_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__field_out(m string) int {rt.P("fixture.go:506:6 ctrl_1__field_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:517:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__field_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:526:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__field_out(m)
	sink(r)
}

func ctrl_1__elem_str(v int) string {rt.P("fixture.go:533:6 ctrl_1__elem_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__elem_out(m string) int {rt.P("fixture.go:544:6 ctrl_1__elem_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctrl_1__elem() {rt.P("fixture.go:553:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__elem_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:561:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__elem_out(m)
	sink(r)
}

func ctrl_1__ref_str(v int) string {rt.P("fixture.go:568:6 ctrl_1__ref_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__ref_out(m string) int {rt.P("fixture.go:579:6 ctrl_1__ref_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:588:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:592:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__ref_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:601:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__ref_out(m)
	sink(r)
}

func flow_map_callback_string__call_str(v string) string {rt.P("fixture.go:608:6 flow_map_callback_string__call_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__call_out(m string) string {rt.P("fixture.go:619:6 flow_map_callback_string__call_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:628:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flow_map_callback_string__call_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:633:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string__call_out(m)
	sinkString(r)
}

func flow_map_callback_string__call() {rt.P("fixture.go:640:6 flow_map_callback_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_map_callback_string__generic_str(v string) string {rt.P("fixture.go:645:6 flow_map_callback_string__generic_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__generic_out(m string) string {rt.P("fixture.go:656:6 flow_map_callback_string__generic_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func flow_map_callback_string__generic() {rt.P("fixture.go:665:6 flow_map_callback_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:670:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	s := flow_map_callback_string__generic_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:676:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string__generic_out(m)
	sinkString(r)
}

func flow_map_callback_string__file_str(v string) string {rt.P("fixture.go:683:6 flow_map_callback_string__file_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__file_out(m string) string {rt.P("fixture.go:694:6 flow_map_callback_string__file_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func flow_map_callback_string__file() {rt.P("fixture.go:703:6 flow_map_callback_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_map_callback_string__pkg() {rt.P("fixture.go:708:6 flow_map_callback_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_map_callback_string__closure_str(v string) string {rt.P("fixture.go:713:6 flow_map_callback_string__closure_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__closure_out(m string) string {rt.P("fixture.go:724:6 flow_map_callback_string__closure_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func flow_map_callback_string__closure() {rt.P("fixture.go:733:6 flow_map_callback_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:735:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		s := flow_map_callback_string__closure_str(x)
		m := strings.Map(func(r rune) rune {rt.P("fixture.go:740:20 func-lit")
			return r + 1
		}, s)
		r := flow_map_callback_string__closure_out(m)
		sinkString(r)
	}
	ctxCl()
}

func flow_map_callback_string__iface_str(v string) string {rt.P("fixture.go:749:6 flow_map_callback_string__iface_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__iface_out(m string) string {rt.P("fixture.go:760:6 flow_map_callback_string__iface_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:773:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flow_map_callback_string__iface_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:778:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string__iface_out(m)
	sinkString(r)
}

func flow_map_callback_string__iface() {rt.P("fixture.go:785:6 flow_map_callback_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

func flow_map_callback_string__field_str(v string) string {rt.P("fixture.go:791:6 flow_map_callback_string__field_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__field_out(m string) string {rt.P("fixture.go:802:6 flow_map_callback_string__field_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

type ctxBoxSE struct{ f string }

func flow_map_callback_string__field() {rt.P("fixture.go:813:6 flow_map_callback_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	s := flow_map_callback_string__field_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:822:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string__field_out(m)
	sinkString(r)
}

func flow_map_callback_string__elem_str(v string) string {rt.P("fixture.go:829:6 flow_map_callback_string__elem_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__elem_out(m string) string {rt.P("fixture.go:840:6 flow_map_callback_string__elem_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func flow_map_callback_string__elem() {rt.P("fixture.go:849:6 flow_map_callback_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	s := flow_map_callback_string__elem_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:857:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string__elem_out(m)
	sinkString(r)
}

func flow_map_callback_string__ref_str(v string) string {rt.P("fixture.go:864:6 flow_map_callback_string__ref_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__ref_out(m string) string {rt.P("fixture.go:875:6 flow_map_callback_string__ref_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:884:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_map_callback_string__ref() {rt.P("fixture.go:888:6 flow_map_callback_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	s := flow_map_callback_string__ref_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:897:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string__ref_out(m)
	sinkString(r)
}

func ctrl_2__call_str(v string) string {rt.P("fixture.go:904:6 ctrl_2__call_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2__call_out(m string) string {rt.P("fixture.go:915:6 ctrl_2__call_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:924:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := ctrl_2__call_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:929:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_2__call_out(m)
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:936:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic_str(v string) string {rt.P("fixture.go:941:6 ctrl_2__generic_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2__generic_out(m string) string {rt.P("fixture.go:952:6 ctrl_2__generic_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctrl_2__generic() {rt.P("fixture.go:961:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:966:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	s := ctrl_2__generic_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:972:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_2__generic_out(m)
	sinkString(r)
}

func ctrl_2__file_str(v string) string {rt.P("fixture.go:979:6 ctrl_2__file_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2__file_out(m string) string {rt.P("fixture.go:990:6 ctrl_2__file_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctrl_2__file() {rt.P("fixture.go:999:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:1004:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure_str(v string) string {rt.P("fixture.go:1009:6 ctrl_2__closure_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2__closure_out(m string) string {rt.P("fixture.go:1020:6 ctrl_2__closure_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctrl_2__closure() {rt.P("fixture.go:1029:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:1031:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		s := ctrl_2__closure_str(x)
		m := strings.Map(func(r rune) rune {rt.P("fixture.go:1036:20 func-lit")
			return r + 1
		}, s)
		r := ctrl_2__closure_out(m)
		sinkString(r)
	}
	ctxCl()
}

func ctrl_2__iface_str(v string) string {rt.P("fixture.go:1045:6 ctrl_2__iface_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2__iface_out(m string) string {rt.P("fixture.go:1056:6 ctrl_2__iface_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:1069:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	s := ctrl_2__iface_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:1074:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_2__iface_out(m)
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:1081:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func ctrl_2__field_str(v string) string {rt.P("fixture.go:1087:6 ctrl_2__field_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2__field_out(m string) string {rt.P("fixture.go:1098:6 ctrl_2__field_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:1109:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	s := ctrl_2__field_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:1118:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_2__field_out(m)
	sinkString(r)
}

func ctrl_2__elem_str(v string) string {rt.P("fixture.go:1125:6 ctrl_2__elem_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2__elem_out(m string) string {rt.P("fixture.go:1136:6 ctrl_2__elem_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctrl_2__elem() {rt.P("fixture.go:1145:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	s := ctrl_2__elem_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:1153:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_2__elem_out(m)
	sinkString(r)
}

func ctrl_2__ref_str(v string) string {rt.P("fixture.go:1160:6 ctrl_2__ref_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2__ref_out(m string) string {rt.P("fixture.go:1171:6 ctrl_2__ref_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:1180:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:1184:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	s := ctrl_2__ref_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:1193:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_2__ref_out(m)
	sinkString(r)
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
	"flow_map_callback_string__call": flow_map_callback_string__call,
	"flow_map_callback_string__generic": flow_map_callback_string__generic,
	"flow_map_callback_string__file": flow_map_callback_string__file,
	"flow_map_callback_string__pkg": flow_map_callback_string__pkg,
	"flow_map_callback_string__closure": flow_map_callback_string__closure,
	"flow_map_callback_string__iface": flow_map_callback_string__iface,
	"flow_map_callback_string__field": flow_map_callback_string__field,
	"flow_map_callback_string__elem": flow_map_callback_string__elem,
	"flow_map_callback_string__ref": flow_map_callback_string__ref,
	"ctrl_2__call": ctrl_2__call,
	"ctrl_2__generic": ctrl_2__generic,
	"ctrl_2__file": ctrl_2__file,
	"ctrl_2__pkg": ctrl_2__pkg,
	"ctrl_2__closure": ctrl_2__closure,
	"ctrl_2__iface": ctrl_2__iface,
	"ctrl_2__field": ctrl_2__field,
	"ctrl_2__elem": ctrl_2__elem,
	"ctrl_2__ref": ctrl_2__ref,
}
