package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/forstmt--loopvar-closure/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:17:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_first__call() {rt.P("fixture.go:25:6 flow_loopvar_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_loopvar_first__generic() {rt.P("fixture.go:30:6 flow_loopvar_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:35:6 ctxGenE")
	ctxSrc := int(ctxP)
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:39:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_first__file() {rt.P("fixture.go:47:6 flow_loopvar_first__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_loopvar_first__pkg() {rt.P("fixture.go:52:6 flow_loopvar_first__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_loopvar_first__closure() {rt.P("fixture.go:57:6 flow_loopvar_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:59:11 func-lit")
		var fs []func() int
		for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
			fs = append(fs, func() int {rt.P("fixture.go:62:20 func-lit")
				return v
			})
		}
		r := fs[0]()
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:76:17 ctxImplE.Run")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:79:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_first__iface() {rt.P("fixture.go:87:6 flow_loopvar_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_loopvar_first__field() {rt.P("fixture.go:95:6 flow_loopvar_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:102:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_first__elem() {rt.P("fixture.go:110:6 flow_loopvar_first__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:116:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:124:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_loopvar_first__ref() {rt.P("fixture.go:128:6 flow_loopvar_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:135:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:143:6 ctxCallC")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:146:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:154:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:159:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:164:6 ctxGenC")
	ctxSrc := int(ctxP)
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:168:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:176:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:181:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:186:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:188:11 func-lit")
		var fs []func() int
		for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
			fs = append(fs, func() int {rt.P("fixture.go:191:20 func-lit")
				return v
			})
		}
		r := fs[0]()
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:205:17 ctxImplC.Run")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:208:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:216:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:224:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:231:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:239:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:245:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:253:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:257:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:264:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:272:6 ctxCallSE")
	var fs []func() string
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("fixture.go:275:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func flow_loopvar_first_string__call() {rt.P("fixture.go:283:6 flow_loopvar_first_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_loopvar_first_string__generic() {rt.P("fixture.go:288:6 flow_loopvar_first_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:293:6 ctxGenSE")
	ctxSrc := string(ctxP)
	var fs []func() string
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("fixture.go:297:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func flow_loopvar_first_string__file() {rt.P("fixture.go:305:6 flow_loopvar_first_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_loopvar_first_string__pkg() {rt.P("fixture.go:310:6 flow_loopvar_first_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_loopvar_first_string__closure() {rt.P("fixture.go:315:6 flow_loopvar_first_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:317:11 func-lit")
		var fs []func() string
		for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
			fs = append(fs, func() string {rt.P("fixture.go:320:20 func-lit")
				return v
			})
		}
		r := fs[0]()
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:334:18 ctxImplSE.Run")
	var fs []func() string
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("fixture.go:337:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func flow_loopvar_first_string__iface() {rt.P("fixture.go:345:6 flow_loopvar_first_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_loopvar_first_string__field() {rt.P("fixture.go:353:6 flow_loopvar_first_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	var fs []func() string
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("fixture.go:360:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func flow_loopvar_first_string__elem() {rt.P("fixture.go:368:6 flow_loopvar_first_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	var fs []func() string
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("fixture.go:374:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:382:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_loopvar_first_string__ref() {rt.P("fixture.go:386:6 flow_loopvar_first_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	var fs []func() string
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("fixture.go:393:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:401:6 ctxCallSC")
	var fs []func() string
	for i, v := 0, "c10"; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() string {rt.P("fixture.go:404:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:412:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:417:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:422:6 ctxGenSC")
	ctxSrc := string(ctxP)
	var fs []func() string
	for i, v := 0, "c10"; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() string {rt.P("fixture.go:426:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:434:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:439:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:444:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:446:11 func-lit")
		var fs []func() string
		for i, v := 0, "c10"; i < 2; i, v = i+1, ctxSrc {
			fs = append(fs, func() string {rt.P("fixture.go:449:20 func-lit")
				return v
			})
		}
		r := fs[0]()
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:463:18 ctxImplSC.Run")
	var fs []func() string
	for i, v := 0, "c10"; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() string {rt.P("fixture.go:466:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:474:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:482:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	var fs []func() string
	for i, v := 0, "c10"; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() string {rt.P("fixture.go:489:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:497:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	var fs []func() string
	for i, v := 0, "c10"; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() string {rt.P("fixture.go:503:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:511:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:515:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	var fs []func() string
	for i, v := 0, "c10"; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() string {rt.P("fixture.go:522:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_loopvar_first__call": flow_loopvar_first__call,
	"flow_loopvar_first__generic": flow_loopvar_first__generic,
	"flow_loopvar_first__file": flow_loopvar_first__file,
	"flow_loopvar_first__pkg": flow_loopvar_first__pkg,
	"flow_loopvar_first__closure": flow_loopvar_first__closure,
	"flow_loopvar_first__iface": flow_loopvar_first__iface,
	"flow_loopvar_first__field": flow_loopvar_first__field,
	"flow_loopvar_first__elem": flow_loopvar_first__elem,
	"flow_loopvar_first__ref": flow_loopvar_first__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_loopvar_first_string__call": flow_loopvar_first_string__call,
	"flow_loopvar_first_string__generic": flow_loopvar_first_string__generic,
	"flow_loopvar_first_string__file": flow_loopvar_first_string__file,
	"flow_loopvar_first_string__pkg": flow_loopvar_first_string__pkg,
	"flow_loopvar_first_string__closure": flow_loopvar_first_string__closure,
	"flow_loopvar_first_string__iface": flow_loopvar_first_string__iface,
	"flow_loopvar_first_string__field": flow_loopvar_first_string__field,
	"flow_loopvar_first_string__elem": flow_loopvar_first_string__elem,
	"flow_loopvar_first_string__ref": flow_loopvar_first_string__ref,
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
