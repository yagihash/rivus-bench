package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/callexpr--builtin/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:25:6 ctxCallE")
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

func flow_builtin_append__call() {rt.P("fixture.go:40:6 flow_builtin_append__call")
	ctxS := source()
	ctxCallE(ctxS)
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
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:61:6 ctxGenE")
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

func flowHiflow_builtin_append__file() int {rt.P("fixture.go:77:6 flowHiflow_builtin_append__file")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append__file() {rt.P("fixture.go:88:6 flow_builtin_append__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_builtin_append__pkg() {rt.P("fixture.go:93:6 flow_builtin_append__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flowHiflow_builtin_append__closure() int {rt.P("fixture.go:98:6 flowHiflow_builtin_append__closure")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append__closure() {rt.P("fixture.go:109:6 flow_builtin_append__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:111:11 func-lit")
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

func flowHiflow_builtin_append__iface() int {rt.P("fixture.go:128:6 flowHiflow_builtin_append__iface")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:143:17 ctxImplE.Run")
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

func flow_builtin_append__iface() {rt.P("fixture.go:158:6 flow_builtin_append__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowHiflow_builtin_append__field() int {rt.P("fixture.go:164:6 flowHiflow_builtin_append__field")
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

func flow_builtin_append__field() {rt.P("fixture.go:177:6 flow_builtin_append__field")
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

func flowHiflow_builtin_append__elem() int {rt.P("fixture.go:196:6 flowHiflow_builtin_append__elem")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append__elem() {rt.P("fixture.go:207:6 flow_builtin_append__elem")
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

func flowHiflow_builtin_append__ref() int {rt.P("fixture.go:225:6 flowHiflow_builtin_append__ref")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:236:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_builtin_append__ref() {rt.P("fixture.go:240:6 flow_builtin_append__ref")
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

func flowHictrl_1__call() int {rt.P("fixture.go:259:6 flowHictrl_1__call")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:270:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:285:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowHictrl_1__generic() int {rt.P("fixture.go:290:6 flowHictrl_1__generic")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_1__generic() {rt.P("fixture.go:301:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:306:6 ctxGenC")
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

func flowHictrl_1__file() int {rt.P("fixture.go:322:6 flowHictrl_1__file")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_1__file() {rt.P("fixture.go:333:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:338:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func flowHictrl_1__closure() int {rt.P("fixture.go:343:6 flowHictrl_1__closure")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_1__closure() {rt.P("fixture.go:354:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:356:11 func-lit")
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

func flowHictrl_1__iface() int {rt.P("fixture.go:373:6 flowHictrl_1__iface")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:388:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:403:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowHictrl_1__field() int {rt.P("fixture.go:409:6 flowHictrl_1__field")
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

func ctrl_1__field() {rt.P("fixture.go:422:6 ctrl_1__field")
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

func flowHictrl_1__elem() int {rt.P("fixture.go:441:6 flowHictrl_1__elem")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_1__elem() {rt.P("fixture.go:452:6 ctrl_1__elem")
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

func flowHictrl_1__ref() int {rt.P("fixture.go:470:6 flowHictrl_1__ref")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:481:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:485:6 ctrl_1__ref")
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

func flowHiflow_builtin_append_string__call() string {rt.P("fixture.go:504:6 flowHiflow_builtin_append_string__call")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:515:6 ctxCallSE")
	a := ctxSrc
	b := "c20"
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append_string__call()
	lo := min(top, c)
	sinkString(hi + lo)
}

func flow_builtin_append_string__call() {rt.P("fixture.go:530:6 flow_builtin_append_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flowHiflow_builtin_append_string__generic() string {rt.P("fixture.go:535:6 flowHiflow_builtin_append_string__generic")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append_string__generic() {rt.P("fixture.go:546:6 flow_builtin_append_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:551:6 ctxGenSE")
	ctxSrc := string(ctxP)
	a := ctxSrc
	b := "c20"
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append_string__generic()
	lo := min(top, c)
	sinkString(hi + lo)
}

func flowHiflow_builtin_append_string__file() string {rt.P("fixture.go:567:6 flowHiflow_builtin_append_string__file")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append_string__file() {rt.P("fixture.go:578:6 flow_builtin_append_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_builtin_append_string__pkg() {rt.P("fixture.go:583:6 flow_builtin_append_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flowHiflow_builtin_append_string__closure() string {rt.P("fixture.go:588:6 flowHiflow_builtin_append_string__closure")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append_string__closure() {rt.P("fixture.go:599:6 flow_builtin_append_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:601:11 func-lit")
		a := ctxSrc
		b := "c20"
		c := "c50"
		u := "c30"
		_ = u
		s := append([]string{}, a)
		t := make([]string, 1)
		copy(t, s)
		hi := max(t[0], b)
		top := flowHiflow_builtin_append_string__closure()
		lo := min(top, c)
		sinkString(hi + lo)
	}
	ctxCl()
}

func flowHiflow_builtin_append_string__iface() string {rt.P("fixture.go:618:6 flowHiflow_builtin_append_string__iface")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:633:18 ctxImplSE.Run")
	a := ctxSrc
	b := "c20"
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append_string__iface()
	lo := min(top, c)
	sinkString(hi + lo)
}

func flow_builtin_append_string__iface() {rt.P("fixture.go:648:6 flow_builtin_append_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

func flowHiflow_builtin_append_string__field() string {rt.P("fixture.go:654:6 flowHiflow_builtin_append_string__field")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxBoxSE struct{ f string }

func flow_builtin_append_string__field() {rt.P("fixture.go:667:6 flow_builtin_append_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	b := "c20"
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append_string__field()
	lo := min(top, c)
	sinkString(hi + lo)
}

func flowHiflow_builtin_append_string__elem() string {rt.P("fixture.go:686:6 flowHiflow_builtin_append_string__elem")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func flow_builtin_append_string__elem() {rt.P("fixture.go:697:6 flow_builtin_append_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	b := "c20"
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append_string__elem()
	lo := min(top, c)
	sinkString(hi + lo)
}

func flowHiflow_builtin_append_string__ref() string {rt.P("fixture.go:715:6 flowHiflow_builtin_append_string__ref")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:726:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_builtin_append_string__ref() {rt.P("fixture.go:730:6 flow_builtin_append_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	b := "c20"
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append_string__ref()
	lo := min(top, c)
	sinkString(hi + lo)
}

func flowHictrl_2__call() string {rt.P("fixture.go:749:6 flowHictrl_2__call")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:760:6 ctxCallSC")
	a := "c10"
	b := "c20"
	c := "c50"
	u := ctxSrc
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_2__call()
	lo := min(top, c)
	sinkString(hi + lo)
}

func ctrl_2__call() {rt.P("fixture.go:775:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func flowHictrl_2__generic() string {rt.P("fixture.go:780:6 flowHictrl_2__generic")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_2__generic() {rt.P("fixture.go:791:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:796:6 ctxGenSC")
	ctxSrc := string(ctxP)
	a := "c10"
	b := "c20"
	c := "c50"
	u := ctxSrc
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_2__generic()
	lo := min(top, c)
	sinkString(hi + lo)
}

func flowHictrl_2__file() string {rt.P("fixture.go:812:6 flowHictrl_2__file")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_2__file() {rt.P("fixture.go:823:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:828:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func flowHictrl_2__closure() string {rt.P("fixture.go:833:6 flowHictrl_2__closure")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_2__closure() {rt.P("fixture.go:844:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:846:11 func-lit")
		a := "c10"
		b := "c20"
		c := "c50"
		u := ctxSrc
		_ = u
		s := append([]string{}, a)
		t := make([]string, 1)
		copy(t, s)
		hi := max(t[0], b)
		top := flowHictrl_2__closure()
		lo := min(top, c)
		sinkString(hi + lo)
	}
	ctxCl()
}

func flowHictrl_2__iface() string {rt.P("fixture.go:863:6 flowHictrl_2__iface")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:878:18 ctxImplSC.Run")
	a := "c10"
	b := "c20"
	c := "c50"
	u := ctxSrc
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_2__iface()
	lo := min(top, c)
	sinkString(hi + lo)
}

func ctrl_2__iface() {rt.P("fixture.go:893:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func flowHictrl_2__field() string {rt.P("fixture.go:899:6 flowHictrl_2__field")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:912:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := "c10"
	b := "c20"
	c := "c50"
	u := ctxSrc
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_2__field()
	lo := min(top, c)
	sinkString(hi + lo)
}

func flowHictrl_2__elem() string {rt.P("fixture.go:931:6 flowHictrl_2__elem")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctrl_2__elem() {rt.P("fixture.go:942:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	a := "c10"
	b := "c20"
	c := "c50"
	u := ctxSrc
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_2__elem()
	lo := min(top, c)
	sinkString(hi + lo)
}

func flowHictrl_2__ref() string {rt.P("fixture.go:960:6 flowHictrl_2__ref")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:971:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:975:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := "c10"
	b := "c20"
	c := "c50"
	u := ctxSrc
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_2__ref()
	lo := min(top, c)
	sinkString(hi + lo)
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
	"flow_builtin_append_string__call": flow_builtin_append_string__call,
	"flow_builtin_append_string__generic": flow_builtin_append_string__generic,
	"flow_builtin_append_string__file": flow_builtin_append_string__file,
	"flow_builtin_append_string__pkg": flow_builtin_append_string__pkg,
	"flow_builtin_append_string__closure": flow_builtin_append_string__closure,
	"flow_builtin_append_string__iface": flow_builtin_append_string__iface,
	"flow_builtin_append_string__field": flow_builtin_append_string__field,
	"flow_builtin_append_string__elem": flow_builtin_append_string__elem,
	"flow_builtin_append_string__ref": flow_builtin_append_string__ref,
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
