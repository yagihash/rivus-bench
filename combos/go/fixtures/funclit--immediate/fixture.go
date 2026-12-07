package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/funclit--immediate/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:19:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func flow_immediate_arg__call() {rt.P("fixture.go:25:6 flow_immediate_arg__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_immediate_arg__generic() {rt.P("fixture.go:30:6 flow_immediate_arg__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:35:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:41:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func flow_immediate_arg__file() {rt.P("fixture.go:47:6 flow_immediate_arg__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_immediate_arg__pkg() {rt.P("fixture.go:52:6 flow_immediate_arg__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_immediate_arg__closure() {rt.P("fixture.go:57:6 flow_immediate_arg__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:59:11 func-lit")
		x := ctxSrc
		k := 20
		u := 30
		_ = u
		r := func(n int) int {rt.P("fixture.go:64:8 func-lit")
			return n + k
		}(x)
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:76:17 ctxImplE.Run")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:81:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func flow_immediate_arg__iface() {rt.P("fixture.go:87:6 flow_immediate_arg__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_immediate_arg__field() {rt.P("fixture.go:95:6 flow_immediate_arg__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:104:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func flow_immediate_arg__elem() {rt.P("fixture.go:110:6 flow_immediate_arg__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:118:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:124:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_immediate_arg__ref() {rt.P("fixture.go:128:6 flow_immediate_arg__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:137:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:143:6 ctxCallC")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:148:7 func-lit")
		return n + k
	}(x)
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
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:170:7 func-lit")
		return n + k
	}(x)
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
		x := 10
		k := 20
		u := ctxSrc
		_ = u
		r := func(n int) int {rt.P("fixture.go:193:8 func-lit")
			return n + k
		}(x)
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:205:17 ctxImplC.Run")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:210:7 func-lit")
		return n + k
	}(x)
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
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:233:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:239:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:247:7 func-lit")
		return n + k
	}(x)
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
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:266:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_immediate_arg__call": flow_immediate_arg__call,
	"flow_immediate_arg__generic": flow_immediate_arg__generic,
	"flow_immediate_arg__file": flow_immediate_arg__file,
	"flow_immediate_arg__pkg": flow_immediate_arg__pkg,
	"flow_immediate_arg__closure": flow_immediate_arg__closure,
	"flow_immediate_arg__iface": flow_immediate_arg__iface,
	"flow_immediate_arg__field": flow_immediate_arg__field,
	"flow_immediate_arg__elem": flow_immediate_arg__elem,
	"flow_immediate_arg__ref": flow_immediate_arg__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
