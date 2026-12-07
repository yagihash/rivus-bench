package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:16:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_first__call() {rt.P("fixture.go:24:6 flow_loopvar_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_loopvar_first__generic() {rt.P("fixture.go:29:6 flow_loopvar_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:34:6 ctxGenE")
	ctxSrc := int(ctxP)
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:38:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_first__closure() {rt.P("fixture.go:46:6 flow_loopvar_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:48:11 func-lit")
		var fs []func() int
		for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
			fs = append(fs, func() int {rt.P("fixture.go:51:20 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:65:17 ctxImplE.Run")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:68:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_first__iface() {rt.P("fixture.go:76:6 flow_loopvar_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_loopvar_first__field() {rt.P("fixture.go:84:6 flow_loopvar_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:91:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_first__elem() {rt.P("fixture.go:99:6 flow_loopvar_first__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:105:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:113:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_loopvar_first__ref() {rt.P("fixture.go:117:6 flow_loopvar_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:124:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:132:6 ctxCallC")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:135:19 func-lit")
			return v
		})
	}
	r := fs[0]()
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
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:157:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctrl_1__closure() {rt.P("fixture.go:165:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:167:11 func-lit")
		var fs []func() int
		for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
			fs = append(fs, func() int {rt.P("fixture.go:170:20 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:184:17 ctxImplC.Run")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:187:19 func-lit")
			return v
		})
	}
	r := fs[0]()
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
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:210:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:218:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:224:19 func-lit")
			return v
		})
	}
	r := fs[0]()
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
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:243:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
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
