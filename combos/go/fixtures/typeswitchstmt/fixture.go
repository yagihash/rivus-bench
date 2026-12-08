package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/typeswitchstmt/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
}

func flow_switch_bound__call() {rt.P("fixture.go:29:6 flow_switch_bound__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_switch_bound__generic() {rt.P("fixture.go:34:6 flow_switch_bound__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:39:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
}

func flow_switch_bound__file() {rt.P("fixture.go:55:6 flow_switch_bound__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_switch_bound__pkg() {rt.P("fixture.go:60:6 flow_switch_bound__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_switch_bound__closure() {rt.P("fixture.go:65:6 flow_switch_bound__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:67:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var i any = x
		var r any = 0
		switch v := i.(type) {
		case string:
			r = v
		case int:
			r = v
		}
		sink(r.(int))
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:88:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
}

func flow_switch_bound__iface() {rt.P("fixture.go:103:6 flow_switch_bound__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_switch_bound__field() {rt.P("fixture.go:111:6 flow_switch_bound__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
}

func flow_switch_bound__elem() {rt.P("fixture.go:130:6 flow_switch_bound__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:148:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_switch_bound__ref() {rt.P("fixture.go:152:6 flow_switch_bound__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:171:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
}

func ctrl_1__call() {rt.P("fixture.go:186:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:191:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:196:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
}

func ctrl_1__file() {rt.P("fixture.go:212:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:217:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:222:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:224:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var i any = x
		var r any = 0
		switch v := i.(type) {
		case string:
			r = v
		case int:
			r = v
		}
		sink(r.(int))
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:245:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
}

func ctrl_1__iface() {rt.P("fixture.go:260:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:268:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
}

func ctrl_1__elem() {rt.P("fixture.go:287:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:305:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:309:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:328:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
}

func flow_switch_bound_string__call() {rt.P("fixture.go:343:6 flow_switch_bound_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_switch_bound_string__generic() {rt.P("fixture.go:348:6 flow_switch_bound_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:353:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
}

func flow_switch_bound_string__file() {rt.P("fixture.go:369:6 flow_switch_bound_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_switch_bound_string__pkg() {rt.P("fixture.go:374:6 flow_switch_bound_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_switch_bound_string__closure() {rt.P("fixture.go:379:6 flow_switch_bound_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:381:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		var i any = x
		var r any = ""
		switch v := i.(type) {
		case string:
			r = v
		case int:
			r = v
		}
		sinkString(r.(string))
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:402:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
}

func flow_switch_bound_string__iface() {rt.P("fixture.go:417:6 flow_switch_bound_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_switch_bound_string__field() {rt.P("fixture.go:425:6 flow_switch_bound_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
}

func flow_switch_bound_string__elem() {rt.P("fixture.go:444:6 flow_switch_bound_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:462:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_switch_bound_string__ref() {rt.P("fixture.go:466:6 flow_switch_bound_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:485:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
}

func ctrl_2__call() {rt.P("fixture.go:500:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:505:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:510:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
}

func ctrl_2__file() {rt.P("fixture.go:526:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:531:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:536:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:538:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		var i any = x
		var r any = ""
		switch v := i.(type) {
		case string:
			r = v
		case int:
			r = v
		}
		sinkString(r.(string))
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:559:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
}

func ctrl_2__iface() {rt.P("fixture.go:574:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:582:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
}

func ctrl_2__elem() {rt.P("fixture.go:601:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:619:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:623:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
}

var flowVariants = map[string]func(){
	"flow_switch_bound__call": flow_switch_bound__call,
	"flow_switch_bound__generic": flow_switch_bound__generic,
	"flow_switch_bound__file": flow_switch_bound__file,
	"flow_switch_bound__pkg": flow_switch_bound__pkg,
	"flow_switch_bound__closure": flow_switch_bound__closure,
	"flow_switch_bound__iface": flow_switch_bound__iface,
	"flow_switch_bound__field": flow_switch_bound__field,
	"flow_switch_bound__elem": flow_switch_bound__elem,
	"flow_switch_bound__ref": flow_switch_bound__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_switch_bound_string__call": flow_switch_bound_string__call,
	"flow_switch_bound_string__generic": flow_switch_bound_string__generic,
	"flow_switch_bound_string__file": flow_switch_bound_string__file,
	"flow_switch_bound_string__pkg": flow_switch_bound_string__pkg,
	"flow_switch_bound_string__closure": flow_switch_bound_string__closure,
	"flow_switch_bound_string__iface": flow_switch_bound_string__iface,
	"flow_switch_bound_string__field": flow_switch_bound_string__field,
	"flow_switch_bound_string__elem": flow_switch_bound_string__elem,
	"flow_switch_bound_string__ref": flow_switch_bound_string__ref,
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
