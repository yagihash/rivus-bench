package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/declstmt--var/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	sink(y)
}

func flow_var_init__call() {rt.P("fixture.go:23:6 flow_var_init__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_var_init__generic() {rt.P("fixture.go:28:6 flow_var_init__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:33:6 ctxGenE")
	ctxSrc := int(ctxP)
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	sink(y)
}

func flow_var_init__file() {rt.P("fixture.go:43:6 flow_var_init__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_var_init__pkg() {rt.P("fixture.go:48:6 flow_var_init__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_var_init__closure() {rt.P("fixture.go:53:6 flow_var_init__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:55:11 func-lit")
		var (
			y = ctxSrc
			z = 20
		)
		_ = z
		sink(y)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:70:17 ctxImplE.Run")
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	sink(y)
}

func flow_var_init__iface() {rt.P("fixture.go:79:6 flow_var_init__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_var_init__field() {rt.P("fixture.go:87:6 flow_var_init__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	sink(y)
}

func flow_var_init__elem() {rt.P("fixture.go:100:6 flow_var_init__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	sink(y)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:112:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_var_init__ref() {rt.P("fixture.go:116:6 flow_var_init__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	sink(y)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:129:6 ctxCallC")
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	sink(y)
}

func ctrl_1__call() {rt.P("fixture.go:138:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:143:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:148:6 ctxGenC")
	ctxSrc := int(ctxP)
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	sink(y)
}

func ctrl_1__file() {rt.P("fixture.go:158:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:163:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:168:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:170:11 func-lit")
		var (
			y = 10
			z = ctxSrc
		)
		_ = z
		sink(y)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:185:17 ctxImplC.Run")
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	sink(y)
}

func ctrl_1__iface() {rt.P("fixture.go:194:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:202:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	sink(y)
}

func ctrl_1__elem() {rt.P("fixture.go:215:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	sink(y)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:227:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:231:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	sink(y)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:244:6 ctxCallSE")
	var (
		y = ctxSrc
		z = "c20"
	)
	_ = z
	sinkString(y)
}

func flow_var_init_string__call() {rt.P("fixture.go:253:6 flow_var_init_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_var_init_string__generic() {rt.P("fixture.go:258:6 flow_var_init_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:263:6 ctxGenSE")
	ctxSrc := string(ctxP)
	var (
		y = ctxSrc
		z = "c20"
	)
	_ = z
	sinkString(y)
}

func flow_var_init_string__file() {rt.P("fixture.go:273:6 flow_var_init_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_var_init_string__pkg() {rt.P("fixture.go:278:6 flow_var_init_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_var_init_string__closure() {rt.P("fixture.go:283:6 flow_var_init_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:285:11 func-lit")
		var (
			y = ctxSrc
			z = "c20"
		)
		_ = z
		sinkString(y)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:300:18 ctxImplSE.Run")
	var (
		y = ctxSrc
		z = "c20"
	)
	_ = z
	sinkString(y)
}

func flow_var_init_string__iface() {rt.P("fixture.go:309:6 flow_var_init_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_var_init_string__field() {rt.P("fixture.go:317:6 flow_var_init_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	var (
		y = ctxSrc
		z = "c20"
	)
	_ = z
	sinkString(y)
}

func flow_var_init_string__elem() {rt.P("fixture.go:330:6 flow_var_init_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	var (
		y = ctxSrc
		z = "c20"
	)
	_ = z
	sinkString(y)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:342:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_var_init_string__ref() {rt.P("fixture.go:346:6 flow_var_init_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	var (
		y = ctxSrc
		z = "c20"
	)
	_ = z
	sinkString(y)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:359:6 ctxCallSC")
	var (
		y = "c10"
		z = ctxSrc
	)
	_ = z
	sinkString(y)
}

func ctrl_2__call() {rt.P("fixture.go:368:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:373:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:378:6 ctxGenSC")
	ctxSrc := string(ctxP)
	var (
		y = "c10"
		z = ctxSrc
	)
	_ = z
	sinkString(y)
}

func ctrl_2__file() {rt.P("fixture.go:388:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:393:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:398:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:400:11 func-lit")
		var (
			y = "c10"
			z = ctxSrc
		)
		_ = z
		sinkString(y)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:415:18 ctxImplSC.Run")
	var (
		y = "c10"
		z = ctxSrc
	)
	_ = z
	sinkString(y)
}

func ctrl_2__iface() {rt.P("fixture.go:424:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:432:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	var (
		y = "c10"
		z = ctxSrc
	)
	_ = z
	sinkString(y)
}

func ctrl_2__elem() {rt.P("fixture.go:445:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	var (
		y = "c10"
		z = ctxSrc
	)
	_ = z
	sinkString(y)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:457:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:461:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	var (
		y = "c10"
		z = ctxSrc
	)
	_ = z
	sinkString(y)
}

var flowVariants = map[string]func(){
	"flow_var_init__call": flow_var_init__call,
	"flow_var_init__generic": flow_var_init__generic,
	"flow_var_init__file": flow_var_init__file,
	"flow_var_init__pkg": flow_var_init__pkg,
	"flow_var_init__closure": flow_var_init__closure,
	"flow_var_init__iface": flow_var_init__iface,
	"flow_var_init__field": flow_var_init__field,
	"flow_var_init__elem": flow_var_init__elem,
	"flow_var_init__ref": flow_var_init__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_var_init_string__call": flow_var_init_string__call,
	"flow_var_init_string__generic": flow_var_init_string__generic,
	"flow_var_init_string__file": flow_var_init_string__file,
	"flow_var_init_string__pkg": flow_var_init_string__pkg,
	"flow_var_init_string__closure": flow_var_init_string__closure,
	"flow_var_init_string__iface": flow_var_init_string__iface,
	"flow_var_init_string__field": flow_var_init_string__field,
	"flow_var_init_string__elem": flow_var_init_string__elem,
	"flow_var_init_string__ref": flow_var_init_string__ref,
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
