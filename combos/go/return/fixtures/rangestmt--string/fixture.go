package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowAsStringint(v int) string {rt.P("fixture.go:13:6 flowAsStringint")
	b := byte(v & 127)
	return string([]byte{b})
}

func flowAsStringstring(v string) string {rt.P("fixture.go:18:6 flowAsStringstring")
	return v
}

func flowAddRuneint(r int, ch rune) int {rt.P("fixture.go:22:6 flowAddRuneint")
	return int(ch)
}

func flowAddRunestring(r string, ch rune) string {rt.P("fixture.go:26:6 flowAddRunestring")
	return r + string(ch)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:30:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	return r
}

func flow_string_rune__call() {rt.P("fixture.go:42:6 flow_string_rune__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_string_rune__generic() {rt.P("fixture.go:48:6 flow_string_rune__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:54:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	return r
}

func flow_string_rune__closure() {rt.P("fixture.go:67:6 flow_string_rune__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:69:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		s := flowAsStringint(x)
		r := 0
		for _, ch := range s {
			r = flowAddRuneint(r, ch)
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:88:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	return r
}

func flow_string_rune__iface() {rt.P("fixture.go:100:6 flow_string_rune__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:109:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	ctxB.f = r
}

func flow_string_rune__field() {rt.P("fixture.go:121:6 flow_string_rune__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:129:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	return []int{r}
}

func flow_string_rune__elem() {rt.P("fixture.go:141:6 flow_string_rune__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:148:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	*ctxO = r
}

func flow_string_rune__ref() {rt.P("fixture.go:160:6 flow_string_rune__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:168:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:180:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:186:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:192:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:205:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:207:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		s := flowAsStringint(x)
		r := 0
		for _, ch := range s {
			r = flowAddRuneint(r, ch)
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:226:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:238:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:247:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:259:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:267:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:279:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:286:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:298:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_string_rune__call": flow_string_rune__call,
	"flow_string_rune__generic": flow_string_rune__generic,
	"flow_string_rune__closure": flow_string_rune__closure,
	"flow_string_rune__iface": flow_string_rune__iface,
	"flow_string_rune__field": flow_string_rune__field,
	"flow_string_rune__elem": flow_string_rune__elem,
	"flow_string_rune__ref": flow_string_rune__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
