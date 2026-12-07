package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:18:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func flow_immediate_arg__call() {rt.P("fixture.go:24:6 flow_immediate_arg__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_immediate_arg__generic() {rt.P("fixture.go:29:6 flow_immediate_arg__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:34:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:40:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func flow_immediate_arg__closure() {rt.P("fixture.go:46:6 flow_immediate_arg__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:48:11 func-lit")
		x := ctxSrc
		k := 20
		u := 30
		_ = u
		r := func(n int) int {rt.P("fixture.go:53:8 func-lit")
			return n + k
		}(x)
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:65:17 ctxImplE.Run")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:70:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func flow_immediate_arg__iface() {rt.P("fixture.go:76:6 flow_immediate_arg__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_immediate_arg__field() {rt.P("fixture.go:84:6 flow_immediate_arg__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:93:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func flow_immediate_arg__elem() {rt.P("fixture.go:99:6 flow_immediate_arg__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:107:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:113:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_immediate_arg__ref() {rt.P("fixture.go:117:6 flow_immediate_arg__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:126:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:132:6 ctxCallC")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:137:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:143:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:148:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:153:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:159:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctrl_1__closure() {rt.P("fixture.go:165:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:167:11 func-lit")
		x := 10
		k := 20
		u := ctxSrc
		_ = u
		r := func(n int) int {rt.P("fixture.go:172:8 func-lit")
			return n + k
		}(x)
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:184:17 ctxImplC.Run")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:189:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:195:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:203:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:212:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:218:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:226:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:232:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:236:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:245:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_immediate_arg__call": flow_immediate_arg__call,
	"flow_immediate_arg__generic": flow_immediate_arg__generic,
	"flow_immediate_arg__closure": flow_immediate_arg__closure,
	"flow_immediate_arg__iface": flow_immediate_arg__iface,
	"flow_immediate_arg__field": flow_immediate_arg__field,
	"flow_immediate_arg__elem": flow_immediate_arg__elem,
	"flow_immediate_arg__ref": flow_immediate_arg__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
