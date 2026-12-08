package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/sliceexpr--string/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowText(v any) string {rt.P("fixture.go:14:6 flowText")
	if s, ok := v.(string); ok {
		return s
	}
	n := v.(int)
	c := byte(n)
	b := []byte{c}
	return string(b)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:24:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func flow_string_substring__call() {rt.P("fixture.go:35:6 flow_string_substring__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_string_substring__generic() {rt.P("fixture.go:40:6 flow_string_substring__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:45:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func flow_string_substring__file() {rt.P("fixture.go:57:6 flow_string_substring__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_string_substring__pkg() {rt.P("fixture.go:62:6 flow_string_substring__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_string_substring__closure() {rt.P("fixture.go:67:6 flow_string_substring__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:69:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := flowText(x)
		n := len(s)
		t := s[n-1:n]
		r := int(t[0])
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:86:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func flow_string_substring__iface() {rt.P("fixture.go:97:6 flow_string_substring__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_string_substring__field() {rt.P("fixture.go:105:6 flow_string_substring__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func flow_string_substring__elem() {rt.P("fixture.go:120:6 flow_string_substring__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:134:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_string_substring__ref() {rt.P("fixture.go:138:6 flow_string_substring__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:153:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:164:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:169:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:174:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:186:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:191:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:196:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:198:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := flowText(x)
		n := len(s)
		t := s[n-1:n]
		r := int(t[0])
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:215:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:226:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:234:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:249:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:263:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:267:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := int(t[0])
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:282:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := string(t[0])
	sinkString(r)
}

func flow_string_substring_string__call() {rt.P("fixture.go:293:6 flow_string_substring_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_string_substring_string__generic() {rt.P("fixture.go:298:6 flow_string_substring_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:303:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := string(t[0])
	sinkString(r)
}

func flow_string_substring_string__file() {rt.P("fixture.go:315:6 flow_string_substring_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_string_substring_string__pkg() {rt.P("fixture.go:320:6 flow_string_substring_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_string_substring_string__closure() {rt.P("fixture.go:325:6 flow_string_substring_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:327:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		s := flowText(x)
		n := len(s)
		t := s[n-1:n]
		r := string(t[0])
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:344:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := string(t[0])
	sinkString(r)
}

func flow_string_substring_string__iface() {rt.P("fixture.go:355:6 flow_string_substring_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_string_substring_string__field() {rt.P("fixture.go:363:6 flow_string_substring_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := string(t[0])
	sinkString(r)
}

func flow_string_substring_string__elem() {rt.P("fixture.go:378:6 flow_string_substring_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := string(t[0])
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:392:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_string_substring_string__ref() {rt.P("fixture.go:396:6 flow_string_substring_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := string(t[0])
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:411:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := string(t[0])
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:422:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:427:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:432:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := string(t[0])
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:444:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:449:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:454:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:456:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		s := flowText(x)
		n := len(s)
		t := s[n-1:n]
		r := string(t[0])
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:473:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := string(t[0])
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:484:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:492:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := string(t[0])
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:507:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := string(t[0])
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:521:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:525:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowText(x)
	n := len(s)
	t := s[n-1:n]
	r := string(t[0])
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_string_substring__call": flow_string_substring__call,
	"flow_string_substring__generic": flow_string_substring__generic,
	"flow_string_substring__file": flow_string_substring__file,
	"flow_string_substring__pkg": flow_string_substring__pkg,
	"flow_string_substring__closure": flow_string_substring__closure,
	"flow_string_substring__iface": flow_string_substring__iface,
	"flow_string_substring__field": flow_string_substring__field,
	"flow_string_substring__elem": flow_string_substring__elem,
	"flow_string_substring__ref": flow_string_substring__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_string_substring_string__call": flow_string_substring_string__call,
	"flow_string_substring_string__generic": flow_string_substring_string__generic,
	"flow_string_substring_string__file": flow_string_substring_string__file,
	"flow_string_substring_string__pkg": flow_string_substring_string__pkg,
	"flow_string_substring_string__closure": flow_string_substring_string__closure,
	"flow_string_substring_string__iface": flow_string_substring_string__iface,
	"flow_string_substring_string__field": flow_string_substring_string__field,
	"flow_string_substring_string__elem": flow_string_substring_string__elem,
	"flow_string_substring_string__ref": flow_string_substring_string__ref,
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
