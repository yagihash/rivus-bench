package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowHiflow_builtin_append__call() int {rt.P("fixture.go:13:6 flowHiflow_builtin_append__call")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:24:6 ctxCallE")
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

func flow_builtin_append__call() {rt.P("fixture.go:39:6 flow_builtin_append__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowHiflow_builtin_append__generic() int {rt.P("fixture.go:45:6 flowHiflow_builtin_append__generic")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append__generic() {rt.P("fixture.go:56:6 flow_builtin_append__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:62:6 ctxGenE")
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

func flowHiflow_builtin_append__closure() int {rt.P("fixture.go:78:6 flowHiflow_builtin_append__closure")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append__closure() {rt.P("fixture.go:89:6 flow_builtin_append__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:91:11 func-lit")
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

func flowHiflow_builtin_append__iface() int {rt.P("fixture.go:109:6 flowHiflow_builtin_append__iface")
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

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:124:17 ctxImplE.Run")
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

func flow_builtin_append__iface() {rt.P("fixture.go:139:6 flow_builtin_append__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowHiflow_builtin_append__field() int {rt.P("fixture.go:146:6 flowHiflow_builtin_append__field")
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

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:159:22 ctxBoxE.Run")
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

func flow_builtin_append__field() {rt.P("fixture.go:174:6 flow_builtin_append__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowHiflow_builtin_append__elem() int {rt.P("fixture.go:182:6 flowHiflow_builtin_append__elem")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:193:6 ctxElemE")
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

func flow_builtin_append__elem() {rt.P("fixture.go:208:6 flow_builtin_append__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowHiflow_builtin_append__ref() int {rt.P("fixture.go:215:6 flowHiflow_builtin_append__ref")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:226:6 ctxOutE")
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

func flow_builtin_append__ref() {rt.P("fixture.go:241:6 flow_builtin_append__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowHictrl_1__call() int {rt.P("fixture.go:249:6 flowHictrl_1__call")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:260:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:275:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowHictrl_1__generic() int {rt.P("fixture.go:281:6 flowHictrl_1__generic")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_1__generic() {rt.P("fixture.go:292:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:298:6 ctxGenC")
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

func flowHictrl_1__closure() int {rt.P("fixture.go:314:6 flowHictrl_1__closure")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_1__closure() {rt.P("fixture.go:325:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:327:11 func-lit")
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

func flowHictrl_1__iface() int {rt.P("fixture.go:345:6 flowHictrl_1__iface")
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

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:360:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:375:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowHictrl_1__field() int {rt.P("fixture.go:382:6 flowHictrl_1__field")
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

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:395:22 ctxBoxC.Run")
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

func ctrl_1__field() {rt.P("fixture.go:410:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowHictrl_1__elem() int {rt.P("fixture.go:418:6 flowHictrl_1__elem")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:429:6 ctxElemC")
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

func ctrl_1__elem() {rt.P("fixture.go:444:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowHictrl_1__ref() int {rt.P("fixture.go:451:6 flowHictrl_1__ref")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:462:6 ctxOutC")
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

func ctrl_1__ref() {rt.P("fixture.go:477:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_builtin_append__call": flow_builtin_append__call,
	"flow_builtin_append__generic": flow_builtin_append__generic,
	"flow_builtin_append__closure": flow_builtin_append__closure,
	"flow_builtin_append__iface": flow_builtin_append__iface,
	"flow_builtin_append__field": flow_builtin_append__field,
	"flow_builtin_append__elem": flow_builtin_append__elem,
	"flow_builtin_append__ref": flow_builtin_append__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
