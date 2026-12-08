package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/callexpr--builtin/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowHiflow_builtin_append__call() int {rt.P("fixture.go:14:6 flowHiflow_builtin_append__call")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:25:6 ctxCallE")
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__call()
	lo := min(top, c)
	return hi + lo
}

func flow_builtin_append__call() {rt.P("fixture.go:40:6 flow_builtin_append__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowHiflow_builtin_append__generic() int {rt.P("fixture.go:46:6 flowHiflow_builtin_append__generic")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append__generic() {rt.P("fixture.go:57:6 flow_builtin_append__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:63:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__generic()
	lo := min(top, c)
	return hi + lo
}

func flowHiflow_builtin_append__file() int {rt.P("fixture.go:79:6 flowHiflow_builtin_append__file")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append__file() {rt.P("fixture.go:90:6 flow_builtin_append__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_builtin_append__pkg() {rt.P("fixture.go:96:6 flow_builtin_append__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flowHiflow_builtin_append__closure() int {rt.P("fixture.go:102:6 flowHiflow_builtin_append__closure")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append__closure() {rt.P("fixture.go:113:6 flow_builtin_append__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:115:11 func-lit")
		a := ctxSrc
		b := 20
		c := 50
		u := 30
		_ = u
		s := append([]int{}, a)
		t := make([]int, 1)
		copy(t, s)
		hi := max(t[0], b)
		top := flowHiflow_builtin_append__closure()
		lo := min(top, c)
		return hi + lo
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowHiflow_builtin_append__iface() int {rt.P("fixture.go:133:6 flowHiflow_builtin_append__iface")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:148:17 ctxImplE.Run")
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__iface()
	lo := min(top, c)
	return hi + lo
}

func flow_builtin_append__iface() {rt.P("fixture.go:163:6 flow_builtin_append__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowHiflow_builtin_append__field() int {rt.P("fixture.go:170:6 flowHiflow_builtin_append__field")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:183:22 ctxBoxE.Run")
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__field()
	lo := min(top, c)
	ctxB.f = hi + lo
}

func flow_builtin_append__field() {rt.P("fixture.go:198:6 flow_builtin_append__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowHiflow_builtin_append__elem() int {rt.P("fixture.go:206:6 flowHiflow_builtin_append__elem")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:217:6 ctxElemE")
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__elem()
	lo := min(top, c)
	return []int{hi + lo}
}

func flow_builtin_append__elem() {rt.P("fixture.go:232:6 flow_builtin_append__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowHiflow_builtin_append__ref() int {rt.P("fixture.go:239:6 flowHiflow_builtin_append__ref")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:250:6 ctxOutE")
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__ref()
	lo := min(top, c)
	*ctxO = hi + lo
}

func flow_builtin_append__ref() {rt.P("fixture.go:265:6 flow_builtin_append__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowHictrl_1__call() int {rt.P("fixture.go:273:6 flowHictrl_1__call")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:284:6 ctxCallC")
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__call()
	lo := min(top, c)
	return hi + lo
}

func ctrl_1__call() {rt.P("fixture.go:299:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowHictrl_1__generic() int {rt.P("fixture.go:305:6 flowHictrl_1__generic")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_1__generic() {rt.P("fixture.go:316:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:322:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__generic()
	lo := min(top, c)
	return hi + lo
}

func flowHictrl_1__file() int {rt.P("fixture.go:338:6 flowHictrl_1__file")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_1__file() {rt.P("fixture.go:349:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:355:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func flowHictrl_1__closure() int {rt.P("fixture.go:361:6 flowHictrl_1__closure")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_1__closure() {rt.P("fixture.go:372:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:374:11 func-lit")
		a := 10
		b := 20
		c := 50
		u := ctxSrc
		_ = u
		s := append([]int{}, a)
		t := make([]int, 1)
		copy(t, s)
		hi := max(t[0], b)
		top := flowHictrl_1__closure()
		lo := min(top, c)
		return hi + lo
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowHictrl_1__iface() int {rt.P("fixture.go:392:6 flowHictrl_1__iface")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:407:17 ctxImplC.Run")
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__iface()
	lo := min(top, c)
	return hi + lo
}

func ctrl_1__iface() {rt.P("fixture.go:422:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowHictrl_1__field() int {rt.P("fixture.go:429:6 flowHictrl_1__field")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:442:22 ctxBoxC.Run")
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__field()
	lo := min(top, c)
	ctxB.f = hi + lo
}

func ctrl_1__field() {rt.P("fixture.go:457:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowHictrl_1__elem() int {rt.P("fixture.go:465:6 flowHictrl_1__elem")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:476:6 ctxElemC")
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__elem()
	lo := min(top, c)
	return []int{hi + lo}
}

func ctrl_1__elem() {rt.P("fixture.go:491:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowHictrl_1__ref() int {rt.P("fixture.go:498:6 flowHictrl_1__ref")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:509:6 ctxOutC")
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__ref()
	lo := min(top, c)
	*ctxO = hi + lo
}

func ctrl_1__ref() {rt.P("fixture.go:524:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_builtin_append__call": flow_builtin_append__call,
	"flow_builtin_append__generic": flow_builtin_append__generic,
	"flow_builtin_append__file": flow_builtin_append__file,
	"flow_builtin_append__pkg": flow_builtin_append__pkg,
	"flow_builtin_append__closure": flow_builtin_append__closure,
	"flow_builtin_append__iface": flow_builtin_append__iface,
	"flow_builtin_append__field": flow_builtin_append__field,
	"flow_builtin_append__elem": flow_builtin_append__elem,
	"flow_builtin_append__ref": flow_builtin_append__ref,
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
