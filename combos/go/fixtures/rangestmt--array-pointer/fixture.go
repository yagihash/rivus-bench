package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/rangestmt--array-pointer/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	a := [2]int{ctxSrc, 20}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_pointer_first__call() {rt.P("fixture.go:28:6 flow_pointer_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_pointer_first__generic() {rt.P("fixture.go:33:6 flow_pointer_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:38:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := [2]int{ctxSrc, 20}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_pointer_first__file() {rt.P("fixture.go:53:6 flow_pointer_first__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_pointer_first__pkg() {rt.P("fixture.go:58:6 flow_pointer_first__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_pointer_first__closure() {rt.P("fixture.go:63:6 flow_pointer_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:65:11 func-lit")
		a := [2]int{ctxSrc, 20}
		c := 30
		p := &a
		r := 0
		for i, v := range p {
			if i == 0 {
				a[1] = c
			}
			r += v
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:85:17 ctxImplE.Run")
	a := [2]int{ctxSrc, 20}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_pointer_first__iface() {rt.P("fixture.go:99:6 flow_pointer_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_pointer_first__field() {rt.P("fixture.go:107:6 flow_pointer_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := [2]int{ctxSrc, 20}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_pointer_first__elem() {rt.P("fixture.go:125:6 flow_pointer_first__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := [2]int{ctxSrc, 20}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:142:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_pointer_first__ref() {rt.P("fixture.go:146:6 flow_pointer_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := [2]int{ctxSrc, 20}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:164:6 ctxCallC")
	a := [2]int{10, ctxSrc}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:178:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:183:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:188:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := [2]int{10, ctxSrc}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:203:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:208:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:213:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:215:11 func-lit")
		a := [2]int{10, ctxSrc}
		c := 30
		p := &a
		r := 0
		for i, v := range p {
			if i == 0 {
				a[1] = c
			}
			r += v
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:235:17 ctxImplC.Run")
	a := [2]int{10, ctxSrc}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:249:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:257:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := [2]int{10, ctxSrc}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:275:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := [2]int{10, ctxSrc}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:292:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:296:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := [2]int{10, ctxSrc}
	c := 30
	p := &a
	r := 0
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:314:6 ctxCallSE")
	a := [2]string{ctxSrc, "c20"}
	c := "c30"
	p := &a
	r := ""
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func flow_pointer_first_string__call() {rt.P("fixture.go:328:6 flow_pointer_first_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_pointer_first_string__generic() {rt.P("fixture.go:333:6 flow_pointer_first_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:338:6 ctxGenSE")
	ctxSrc := string(ctxP)
	a := [2]string{ctxSrc, "c20"}
	c := "c30"
	p := &a
	r := ""
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func flow_pointer_first_string__file() {rt.P("fixture.go:353:6 flow_pointer_first_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_pointer_first_string__pkg() {rt.P("fixture.go:358:6 flow_pointer_first_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_pointer_first_string__closure() {rt.P("fixture.go:363:6 flow_pointer_first_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:365:11 func-lit")
		a := [2]string{ctxSrc, "c20"}
		c := "c30"
		p := &a
		r := ""
		for i, v := range p {
			if i == 0 {
				a[1] = c
			}
			r += v
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:385:18 ctxImplSE.Run")
	a := [2]string{ctxSrc, "c20"}
	c := "c30"
	p := &a
	r := ""
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func flow_pointer_first_string__iface() {rt.P("fixture.go:399:6 flow_pointer_first_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_pointer_first_string__field() {rt.P("fixture.go:407:6 flow_pointer_first_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := [2]string{ctxSrc, "c20"}
	c := "c30"
	p := &a
	r := ""
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func flow_pointer_first_string__elem() {rt.P("fixture.go:425:6 flow_pointer_first_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	a := [2]string{ctxSrc, "c20"}
	c := "c30"
	p := &a
	r := ""
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:442:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_pointer_first_string__ref() {rt.P("fixture.go:446:6 flow_pointer_first_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := [2]string{ctxSrc, "c20"}
	c := "c30"
	p := &a
	r := ""
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:464:6 ctxCallSC")
	a := [2]string{"c10", ctxSrc}
	c := "c30"
	p := &a
	r := ""
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:478:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:483:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:488:6 ctxGenSC")
	ctxSrc := string(ctxP)
	a := [2]string{"c10", ctxSrc}
	c := "c30"
	p := &a
	r := ""
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:503:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:508:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:513:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:515:11 func-lit")
		a := [2]string{"c10", ctxSrc}
		c := "c30"
		p := &a
		r := ""
		for i, v := range p {
			if i == 0 {
				a[1] = c
			}
			r += v
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:535:18 ctxImplSC.Run")
	a := [2]string{"c10", ctxSrc}
	c := "c30"
	p := &a
	r := ""
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:549:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:557:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := [2]string{"c10", ctxSrc}
	c := "c30"
	p := &a
	r := ""
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:575:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	a := [2]string{"c10", ctxSrc}
	c := "c30"
	p := &a
	r := ""
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:592:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:596:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := [2]string{"c10", ctxSrc}
	c := "c30"
	p := &a
	r := ""
	for i, v := range p {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_pointer_first__call": flow_pointer_first__call,
	"flow_pointer_first__generic": flow_pointer_first__generic,
	"flow_pointer_first__file": flow_pointer_first__file,
	"flow_pointer_first__pkg": flow_pointer_first__pkg,
	"flow_pointer_first__closure": flow_pointer_first__closure,
	"flow_pointer_first__iface": flow_pointer_first__iface,
	"flow_pointer_first__field": flow_pointer_first__field,
	"flow_pointer_first__elem": flow_pointer_first__elem,
	"flow_pointer_first__ref": flow_pointer_first__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_pointer_first_string__call": flow_pointer_first_string__call,
	"flow_pointer_first_string__generic": flow_pointer_first_string__generic,
	"flow_pointer_first_string__file": flow_pointer_first_string__file,
	"flow_pointer_first_string__pkg": flow_pointer_first_string__pkg,
	"flow_pointer_first_string__closure": flow_pointer_first_string__closure,
	"flow_pointer_first_string__iface": flow_pointer_first_string__iface,
	"flow_pointer_first_string__field": flow_pointer_first_string__field,
	"flow_pointer_first_string__elem": flow_pointer_first_string__elem,
	"flow_pointer_first_string__ref": flow_pointer_first_string__ref,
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
