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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:24:6 ctxCallE")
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
	sink(hi + lo)
}

func flow_builtin_append__call() {rt.P("fixture.go:39:6 flow_builtin_append__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowHiflow_builtin_append__generic() int {rt.P("fixture.go:44:6 flowHiflow_builtin_append__generic")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append__generic() {rt.P("fixture.go:55:6 flow_builtin_append__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:60:6 ctxGenE")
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
	sink(hi + lo)
}

func flowHiflow_builtin_append__closure() int {rt.P("fixture.go:76:6 flowHiflow_builtin_append__closure")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append__closure() {rt.P("fixture.go:87:6 flow_builtin_append__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:89:11 func-lit")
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
		sink(hi + lo)
	}
	ctxCl()
}

func flowHiflow_builtin_append__iface() int {rt.P("fixture.go:106:6 flowHiflow_builtin_append__iface")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:121:17 ctxImplE.Run")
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
	sink(hi + lo)
}

func flow_builtin_append__iface() {rt.P("fixture.go:136:6 flow_builtin_append__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowHiflow_builtin_append__field() int {rt.P("fixture.go:142:6 flowHiflow_builtin_append__field")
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

func flow_builtin_append__field() {rt.P("fixture.go:155:6 flow_builtin_append__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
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
	sink(hi + lo)
}

func flowHiflow_builtin_append__elem() int {rt.P("fixture.go:174:6 flowHiflow_builtin_append__elem")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append__elem() {rt.P("fixture.go:185:6 flow_builtin_append__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(hi + lo)
}

func flowHiflow_builtin_append__ref() int {rt.P("fixture.go:203:6 flowHiflow_builtin_append__ref")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:214:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_builtin_append__ref() {rt.P("fixture.go:218:6 flow_builtin_append__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(hi + lo)
}

func flowHictrl_1__call() int {rt.P("fixture.go:237:6 flowHictrl_1__call")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:248:6 ctxCallC")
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
	sink(hi + lo)
}

func ctrl_1__call() {rt.P("fixture.go:263:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowHictrl_1__generic() int {rt.P("fixture.go:268:6 flowHictrl_1__generic")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_1__generic() {rt.P("fixture.go:279:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:284:6 ctxGenC")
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
	sink(hi + lo)
}

func flowHictrl_1__closure() int {rt.P("fixture.go:300:6 flowHictrl_1__closure")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_1__closure() {rt.P("fixture.go:311:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:313:11 func-lit")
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
		sink(hi + lo)
	}
	ctxCl()
}

func flowHictrl_1__iface() int {rt.P("fixture.go:330:6 flowHictrl_1__iface")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:345:17 ctxImplC.Run")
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
	sink(hi + lo)
}

func ctrl_1__iface() {rt.P("fixture.go:360:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowHictrl_1__field() int {rt.P("fixture.go:366:6 flowHictrl_1__field")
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

func ctrl_1__field() {rt.P("fixture.go:379:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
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
	sink(hi + lo)
}

func flowHictrl_1__elem() int {rt.P("fixture.go:398:6 flowHictrl_1__elem")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_1__elem() {rt.P("fixture.go:409:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(hi + lo)
}

func flowHictrl_1__ref() int {rt.P("fixture.go:427:6 flowHictrl_1__ref")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:438:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:442:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(hi + lo)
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
