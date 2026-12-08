package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:16:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return r
}

func flow_loopvar_first__call() {rt.P("fixture.go:24:6 flow_loopvar_first__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_loopvar_first__generic() {rt.P("fixture.go:30:6 flow_loopvar_first__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:40:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return r
}

func flow_loopvar_first__closure() {rt.P("fixture.go:48:6 flow_loopvar_first__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:50:11 func-lit")
		var fs []func() int
		for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
			fs = append(fs, func() int {rt.P("fixture.go:53:20 func-lit")
				return v
			})
		}
		r := fs[0]()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:68:17 ctxImplE.Run")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:71:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return r
}

func flow_loopvar_first__iface() {rt.P("fixture.go:79:6 flow_loopvar_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:88:22 ctxBoxE.Run")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:91:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	ctxB.f = r
}

func flow_loopvar_first__field() {rt.P("fixture.go:99:6 flow_loopvar_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:107:6 ctxElemE")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:110:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return []int{r}
}

func flow_loopvar_first__elem() {rt.P("fixture.go:118:6 flow_loopvar_first__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:125:6 ctxOutE")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:128:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	*ctxO = r
}

func flow_loopvar_first__ref() {rt.P("fixture.go:136:6 flow_loopvar_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:144:6 ctxCallC")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:147:19 func-lit")
			return v
		})
	}
	r := fs[0]()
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
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:171:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:179:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:181:11 func-lit")
		var fs []func() int
		for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
			fs = append(fs, func() int {rt.P("fixture.go:184:20 func-lit")
				return v
			})
		}
		r := fs[0]()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:199:17 ctxImplC.Run")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:202:19 func-lit")
			return v
		})
	}
	r := fs[0]()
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
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:222:19 func-lit")
			return v
		})
	}
	r := fs[0]()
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
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:241:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:249:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:256:6 ctxOutC")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:259:19 func-lit")
			return v
		})
	}
	r := fs[0]()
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
	"flow_loopvar_first__call": flow_loopvar_first__call,
	"flow_loopvar_first__generic": flow_loopvar_first__generic,
	"flow_loopvar_first__closure": flow_loopvar_first__closure,
	"flow_loopvar_first__iface": flow_loopvar_first__iface,
	"flow_loopvar_first__field": flow_loopvar_first__field,
	"flow_loopvar_first__elem": flow_loopvar_first__elem,
	"flow_loopvar_first__ref": flow_loopvar_first__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
