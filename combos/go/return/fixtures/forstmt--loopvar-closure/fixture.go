package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/forstmt--loopvar-closure/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:17:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return r
}

func flow_loopvar_first__call() {rt.P("fixture.go:25:6 flow_loopvar_first__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_loopvar_first__generic() {rt.P("fixture.go:31:6 flow_loopvar_first__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:37:6 ctxGenE")
	ctxSrc := int(ctxP)
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:41:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return r
}

func flow_loopvar_first__file() {rt.P("fixture.go:49:6 flow_loopvar_first__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_loopvar_first__pkg() {rt.P("fixture.go:55:6 flow_loopvar_first__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_loopvar_first__closure() {rt.P("fixture.go:61:6 flow_loopvar_first__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:63:11 func-lit")
		var fs []func() int
		for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
			fs = append(fs, func() int {rt.P("fixture.go:66:20 func-lit")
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

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:81:17 ctxImplE.Run")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:84:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return r
}

func flow_loopvar_first__iface() {rt.P("fixture.go:92:6 flow_loopvar_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:101:22 ctxBoxE.Run")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:104:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	ctxB.f = r
}

func flow_loopvar_first__field() {rt.P("fixture.go:112:6 flow_loopvar_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:120:6 ctxElemE")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:123:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return []int{r}
}

func flow_loopvar_first__elem() {rt.P("fixture.go:131:6 flow_loopvar_first__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:138:6 ctxOutE")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:141:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	*ctxO = r
}

func flow_loopvar_first__ref() {rt.P("fixture.go:149:6 flow_loopvar_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:157:6 ctxCallC")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:160:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return r
}

func ctrl_1__call() {rt.P("fixture.go:168:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:174:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:180:6 ctxGenC")
	ctxSrc := int(ctxP)
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:184:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return r
}

func ctrl_1__file() {rt.P("fixture.go:192:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:198:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:204:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:206:11 func-lit")
		var fs []func() int
		for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
			fs = append(fs, func() int {rt.P("fixture.go:209:20 func-lit")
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

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:224:17 ctxImplC.Run")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:227:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:235:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:244:22 ctxBoxC.Run")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:247:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:255:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:263:6 ctxElemC")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:266:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:274:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:281:6 ctxOutC")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:284:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:292:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
}
