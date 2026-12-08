package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/switchstmt--tag/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	t := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = ctxSrc
	case 1:
		r = 20
	}
	sink(r)
}

func flow_tag_zero__call() {rt.P("fixture.go:31:6 flow_tag_zero__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_tag_zero__generic() {rt.P("fixture.go:36:6 flow_tag_zero__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:41:6 ctxGenE")
	ctxSrc := int(ctxP)
	t := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = ctxSrc
	case 1:
		r = 20
	}
	sink(r)
}

func flow_tag_zero__file() {rt.P("fixture.go:59:6 flow_tag_zero__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_tag_zero__pkg() {rt.P("fixture.go:64:6 flow_tag_zero__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_tag_zero__closure() {rt.P("fixture.go:69:6 flow_tag_zero__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:71:11 func-lit")
		t := 30 & 1
		u := 40
		_ = u
		if rt.D() {
			t = 1
		}
		r := 0
		switch t {
		case 0:
			r = ctxSrc
		case 1:
			r = 20
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:94:17 ctxImplE.Run")
	t := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = ctxSrc
	case 1:
		r = 20
	}
	sink(r)
}

func flow_tag_zero__iface() {rt.P("fixture.go:111:6 flow_tag_zero__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_tag_zero__field() {rt.P("fixture.go:119:6 flow_tag_zero__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	t := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = ctxSrc
	case 1:
		r = 20
	}
	sink(r)
}

func flow_tag_zero__elem() {rt.P("fixture.go:140:6 flow_tag_zero__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	t := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = ctxSrc
	case 1:
		r = 20
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:160:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_tag_zero__ref() {rt.P("fixture.go:164:6 flow_tag_zero__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	t := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = ctxSrc
	case 1:
		r = 20
	}
	sink(r)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:185:6 ctxCallI")
	t := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func flow_tag_select__call() {rt.P("fixture.go:202:6 flow_tag_select__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_tag_select__generic() {rt.P("fixture.go:207:6 flow_tag_select__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:212:6 ctxGenI")
	ctxSrc := int(ctxP)
	t := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func flow_tag_select__file() {rt.P("fixture.go:230:6 flow_tag_select__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_tag_select__pkg() {rt.P("fixture.go:235:6 flow_tag_select__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_tag_select__closure() {rt.P("fixture.go:240:6 flow_tag_select__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:242:11 func-lit")
		t := ctxSrc & 1
		u := 40
		_ = u
		if rt.D() {
			t = 1
		}
		r := 0
		switch t {
		case 0:
			r = 10
		case 1:
			r = 20
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:265:17 ctxImplI.Run")
	t := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func flow_tag_select__iface() {rt.P("fixture.go:282:6 flow_tag_select__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_tag_select__field() {rt.P("fixture.go:290:6 flow_tag_select__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	t := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func flow_tag_select__elem() {rt.P("fixture.go:311:6 flow_tag_select__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	t := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:331:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_tag_select__ref() {rt.P("fixture.go:335:6 flow_tag_select__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	t := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:356:6 ctxCallC")
	t := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:373:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:378:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:383:6 ctxGenC")
	ctxSrc := int(ctxP)
	t := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:401:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:406:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:411:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:413:11 func-lit")
		t := 30 & 1
		u := ctxSrc
		_ = u
		if rt.D() {
			t = 1
		}
		r := 0
		switch t {
		case 0:
			r = 10
		case 1:
			r = 20
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:436:17 ctxImplC.Run")
	t := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:453:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:461:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	t := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:482:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	t := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:502:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:506:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	t := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		t = 1
	}
	r := 0
	switch t {
	case 0:
		r = 10
	case 1:
		r = 20
	}
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:527:6 ctxCallSE")
	t := 30 & 1
	u := "c40"
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = ctxSrc
	case 1:
		r = "c20"
	}
	sinkString(r)
}

func flow_tag_zero_string__call() {rt.P("fixture.go:544:6 flow_tag_zero_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_tag_zero_string__generic() {rt.P("fixture.go:549:6 flow_tag_zero_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:554:6 ctxGenSE")
	ctxSrc := string(ctxP)
	t := 30 & 1
	u := "c40"
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = ctxSrc
	case 1:
		r = "c20"
	}
	sinkString(r)
}

func flow_tag_zero_string__file() {rt.P("fixture.go:572:6 flow_tag_zero_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_tag_zero_string__pkg() {rt.P("fixture.go:577:6 flow_tag_zero_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_tag_zero_string__closure() {rt.P("fixture.go:582:6 flow_tag_zero_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:584:11 func-lit")
		t := 30 & 1
		u := "c40"
		_ = u
		if rt.D() {
			t = 1
		}
		r := ""
		switch t {
		case 0:
			r = ctxSrc
		case 1:
			r = "c20"
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:607:18 ctxImplSE.Run")
	t := 30 & 1
	u := "c40"
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = ctxSrc
	case 1:
		r = "c20"
	}
	sinkString(r)
}

func flow_tag_zero_string__iface() {rt.P("fixture.go:624:6 flow_tag_zero_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_tag_zero_string__field() {rt.P("fixture.go:632:6 flow_tag_zero_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	t := 30 & 1
	u := "c40"
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = ctxSrc
	case 1:
		r = "c20"
	}
	sinkString(r)
}

func flow_tag_zero_string__elem() {rt.P("fixture.go:653:6 flow_tag_zero_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	t := 30 & 1
	u := "c40"
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = ctxSrc
	case 1:
		r = "c20"
	}
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:673:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_tag_zero_string__ref() {rt.P("fixture.go:677:6 flow_tag_zero_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	t := 30 & 1
	u := "c40"
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = ctxSrc
	case 1:
		r = "c20"
	}
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:698:6 ctxCallSC")
	t := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = "c10"
	case 1:
		r = "c20"
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:715:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:720:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:725:6 ctxGenSC")
	ctxSrc := string(ctxP)
	t := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = "c10"
	case 1:
		r = "c20"
	}
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:743:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:748:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:753:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:755:11 func-lit")
		t := 30 & 1
		u := ctxSrc
		_ = u
		if rt.D() {
			t = 1
		}
		r := ""
		switch t {
		case 0:
			r = "c10"
		case 1:
			r = "c20"
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:778:18 ctxImplSC.Run")
	t := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = "c10"
	case 1:
		r = "c20"
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:795:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:803:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	t := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = "c10"
	case 1:
		r = "c20"
	}
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:824:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	t := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = "c10"
	case 1:
		r = "c20"
	}
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:844:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:848:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	t := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		t = 1
	}
	r := ""
	switch t {
	case 0:
		r = "c10"
	case 1:
		r = "c20"
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_tag_zero__call": flow_tag_zero__call,
	"flow_tag_zero__generic": flow_tag_zero__generic,
	"flow_tag_zero__file": flow_tag_zero__file,
	"flow_tag_zero__pkg": flow_tag_zero__pkg,
	"flow_tag_zero__closure": flow_tag_zero__closure,
	"flow_tag_zero__iface": flow_tag_zero__iface,
	"flow_tag_zero__field": flow_tag_zero__field,
	"flow_tag_zero__elem": flow_tag_zero__elem,
	"flow_tag_zero__ref": flow_tag_zero__ref,
	"flow_tag_select__call": flow_tag_select__call,
	"flow_tag_select__generic": flow_tag_select__generic,
	"flow_tag_select__file": flow_tag_select__file,
	"flow_tag_select__pkg": flow_tag_select__pkg,
	"flow_tag_select__closure": flow_tag_select__closure,
	"flow_tag_select__iface": flow_tag_select__iface,
	"flow_tag_select__field": flow_tag_select__field,
	"flow_tag_select__elem": flow_tag_select__elem,
	"flow_tag_select__ref": flow_tag_select__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_tag_zero_string__call": flow_tag_zero_string__call,
	"flow_tag_zero_string__generic": flow_tag_zero_string__generic,
	"flow_tag_zero_string__file": flow_tag_zero_string__file,
	"flow_tag_zero_string__pkg": flow_tag_zero_string__pkg,
	"flow_tag_zero_string__closure": flow_tag_zero_string__closure,
	"flow_tag_zero_string__iface": flow_tag_zero_string__iface,
	"flow_tag_zero_string__field": flow_tag_zero_string__field,
	"flow_tag_zero_string__elem": flow_tag_zero_string__elem,
	"flow_tag_zero_string__ref": flow_tag_zero_string__ref,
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
