package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/funclit--closure/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	x := 10
	f := func() int {rt.P("fixture.go:16:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	sink(r)
}

func flow_capture_by_reference__call() {rt.P("fixture.go:26:6 flow_capture_by_reference__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_capture_by_reference__generic() {rt.P("fixture.go:31:6 flow_capture_by_reference__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 10
	f := func() int {rt.P("fixture.go:39:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	sink(r)
}

func flow_capture_by_reference__file() {rt.P("fixture.go:49:6 flow_capture_by_reference__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_capture_by_reference__pkg() {rt.P("fixture.go:54:6 flow_capture_by_reference__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_capture_by_reference__closure() {rt.P("fixture.go:59:6 flow_capture_by_reference__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:61:11 func-lit")
		x := 10
		f := func() int {rt.P("fixture.go:63:8 func-lit")
			return x
		}
		x = ctxSrc
		u := 30
		_ = u
		r := f()
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:79:17 ctxImplE.Run")
	x := 10
	f := func() int {rt.P("fixture.go:81:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	sink(r)
}

func flow_capture_by_reference__iface() {rt.P("fixture.go:91:6 flow_capture_by_reference__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_capture_by_reference__field() {rt.P("fixture.go:99:6 flow_capture_by_reference__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	f := func() int {rt.P("fixture.go:105:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	sink(r)
}

func flow_capture_by_reference__elem() {rt.P("fixture.go:115:6 flow_capture_by_reference__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	f := func() int {rt.P("fixture.go:120:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:130:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_capture_by_reference__ref() {rt.P("fixture.go:134:6 flow_capture_by_reference__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	f := func() int {rt.P("fixture.go:140:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:150:6 ctxCallC")
	x := ctxSrc
	f := func() int {rt.P("fixture.go:152:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:162:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:167:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:172:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := ctxSrc
	f := func() int {rt.P("fixture.go:175:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:185:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:190:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:195:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:197:11 func-lit")
		x := ctxSrc
		f := func() int {rt.P("fixture.go:199:8 func-lit")
			return x
		}
		x = 20
		u := 30
		_ = u
		r := f()
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:215:17 ctxImplC.Run")
	x := ctxSrc
	f := func() int {rt.P("fixture.go:217:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:227:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:235:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	f := func() int {rt.P("fixture.go:241:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:251:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	f := func() int {rt.P("fixture.go:256:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:266:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:270:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	f := func() int {rt.P("fixture.go:276:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:286:6 ctxCallSE")
	x := "c10"
	f := func() string {rt.P("fixture.go:288:7 func-lit")
		return x
	}
	x = ctxSrc
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

func flow_capture_by_reference_string__call() {rt.P("fixture.go:298:6 flow_capture_by_reference_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_capture_by_reference_string__generic() {rt.P("fixture.go:303:6 flow_capture_by_reference_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:308:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := "c10"
	f := func() string {rt.P("fixture.go:311:7 func-lit")
		return x
	}
	x = ctxSrc
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

func flow_capture_by_reference_string__file() {rt.P("fixture.go:321:6 flow_capture_by_reference_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_capture_by_reference_string__pkg() {rt.P("fixture.go:326:6 flow_capture_by_reference_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_capture_by_reference_string__closure() {rt.P("fixture.go:331:6 flow_capture_by_reference_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:333:11 func-lit")
		x := "c10"
		f := func() string {rt.P("fixture.go:335:8 func-lit")
			return x
		}
		x = ctxSrc
		u := "c30"
		_ = u
		r := f()
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:351:18 ctxImplSE.Run")
	x := "c10"
	f := func() string {rt.P("fixture.go:353:7 func-lit")
		return x
	}
	x = ctxSrc
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

func flow_capture_by_reference_string__iface() {rt.P("fixture.go:363:6 flow_capture_by_reference_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_capture_by_reference_string__field() {rt.P("fixture.go:371:6 flow_capture_by_reference_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	f := func() string {rt.P("fixture.go:377:7 func-lit")
		return x
	}
	x = ctxSrc
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

func flow_capture_by_reference_string__elem() {rt.P("fixture.go:387:6 flow_capture_by_reference_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	f := func() string {rt.P("fixture.go:392:7 func-lit")
		return x
	}
	x = ctxSrc
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:402:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_capture_by_reference_string__ref() {rt.P("fixture.go:406:6 flow_capture_by_reference_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	f := func() string {rt.P("fixture.go:412:7 func-lit")
		return x
	}
	x = ctxSrc
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:422:6 ctxCallSC")
	x := ctxSrc
	f := func() string {rt.P("fixture.go:424:7 func-lit")
		return x
	}
	x = "c20"
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:434:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:439:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:444:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := ctxSrc
	f := func() string {rt.P("fixture.go:447:7 func-lit")
		return x
	}
	x = "c20"
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:457:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:462:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:467:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:469:11 func-lit")
		x := ctxSrc
		f := func() string {rt.P("fixture.go:471:8 func-lit")
			return x
		}
		x = "c20"
		u := "c30"
		_ = u
		r := f()
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:487:18 ctxImplSC.Run")
	x := ctxSrc
	f := func() string {rt.P("fixture.go:489:7 func-lit")
		return x
	}
	x = "c20"
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:499:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:507:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	f := func() string {rt.P("fixture.go:513:7 func-lit")
		return x
	}
	x = "c20"
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:523:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	f := func() string {rt.P("fixture.go:528:7 func-lit")
		return x
	}
	x = "c20"
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:538:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:542:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	f := func() string {rt.P("fixture.go:548:7 func-lit")
		return x
	}
	x = "c20"
	u := "c30"
	_ = u
	r := f()
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_capture_by_reference__call": flow_capture_by_reference__call,
	"flow_capture_by_reference__generic": flow_capture_by_reference__generic,
	"flow_capture_by_reference__file": flow_capture_by_reference__file,
	"flow_capture_by_reference__pkg": flow_capture_by_reference__pkg,
	"flow_capture_by_reference__closure": flow_capture_by_reference__closure,
	"flow_capture_by_reference__iface": flow_capture_by_reference__iface,
	"flow_capture_by_reference__field": flow_capture_by_reference__field,
	"flow_capture_by_reference__elem": flow_capture_by_reference__elem,
	"flow_capture_by_reference__ref": flow_capture_by_reference__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_capture_by_reference_string__call": flow_capture_by_reference_string__call,
	"flow_capture_by_reference_string__generic": flow_capture_by_reference_string__generic,
	"flow_capture_by_reference_string__file": flow_capture_by_reference_string__file,
	"flow_capture_by_reference_string__pkg": flow_capture_by_reference_string__pkg,
	"flow_capture_by_reference_string__closure": flow_capture_by_reference_string__closure,
	"flow_capture_by_reference_string__iface": flow_capture_by_reference_string__iface,
	"flow_capture_by_reference_string__field": flow_capture_by_reference_string__field,
	"flow_capture_by_reference_string__elem": flow_capture_by_reference_string__elem,
	"flow_capture_by_reference_string__ref": flow_capture_by_reference_string__ref,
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
