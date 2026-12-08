package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:18:7 func-lit")
		return n + k
	}(x)
	return r
}

func flow_immediate_arg__call() {rt.P("fixture.go:24:6 flow_immediate_arg__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_immediate_arg__generic() {rt.P("fixture.go:30:6 flow_immediate_arg__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:42:7 func-lit")
		return n + k
	}(x)
	return r
}

func flow_immediate_arg__closure() {rt.P("fixture.go:48:6 flow_immediate_arg__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:50:11 func-lit")
		x := ctxSrc
		k := 20
		u := 30
		_ = u
		r := func(n int) int {rt.P("fixture.go:55:8 func-lit")
			return n + k
		}(x)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:68:17 ctxImplE.Run")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:73:7 func-lit")
		return n + k
	}(x)
	return r
}

func flow_immediate_arg__iface() {rt.P("fixture.go:79:6 flow_immediate_arg__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:88:22 ctxBoxE.Run")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:93:7 func-lit")
		return n + k
	}(x)
	ctxB.f = r
}

func flow_immediate_arg__field() {rt.P("fixture.go:99:6 flow_immediate_arg__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:107:6 ctxElemE")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:112:7 func-lit")
		return n + k
	}(x)
	return []int{r}
}

func flow_immediate_arg__elem() {rt.P("fixture.go:118:6 flow_immediate_arg__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:125:6 ctxOutE")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:130:7 func-lit")
		return n + k
	}(x)
	*ctxO = r
}

func flow_immediate_arg__ref() {rt.P("fixture.go:136:6 flow_immediate_arg__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:144:6 ctxCallC")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:149:7 func-lit")
		return n + k
	}(x)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:155:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:161:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:167:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:173:7 func-lit")
		return n + k
	}(x)
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:179:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:181:11 func-lit")
		x := 10
		k := 20
		u := ctxSrc
		_ = u
		r := func(n int) int {rt.P("fixture.go:186:8 func-lit")
			return n + k
		}(x)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:199:17 ctxImplC.Run")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:204:7 func-lit")
		return n + k
	}(x)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:210:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:219:22 ctxBoxC.Run")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:224:7 func-lit")
		return n + k
	}(x)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:230:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:238:6 ctxElemC")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:243:7 func-lit")
		return n + k
	}(x)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:249:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:256:6 ctxOutC")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:261:7 func-lit")
		return n + k
	}(x)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:267:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
