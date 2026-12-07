package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/rangestmt--loopvar-closure/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	s := []int{ctxSrc, 20}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:18:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_capture__call() {rt.P("fixture.go:26:6 flow_loopvar_capture__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_loopvar_capture__generic() {rt.P("fixture.go:31:6 flow_loopvar_capture__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := []int{ctxSrc, 20}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:41:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_capture__file() {rt.P("fixture.go:49:6 flow_loopvar_capture__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_loopvar_capture__pkg() {rt.P("fixture.go:54:6 flow_loopvar_capture__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_loopvar_capture__closure() {rt.P("fixture.go:59:6 flow_loopvar_capture__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:61:11 func-lit")
		s := []int{ctxSrc, 20}
		var fs []func() int
		for _, v := range s {
			fs = append(fs, func() int {rt.P("fixture.go:65:20 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:79:17 ctxImplE.Run")
	s := []int{ctxSrc, 20}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:83:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_capture__iface() {rt.P("fixture.go:91:6 flow_loopvar_capture__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_loopvar_capture__field() {rt.P("fixture.go:99:6 flow_loopvar_capture__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := []int{ctxSrc, 20}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:107:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_capture__elem() {rt.P("fixture.go:115:6 flow_loopvar_capture__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := []int{ctxSrc, 20}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:122:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:130:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_loopvar_capture__ref() {rt.P("fixture.go:134:6 flow_loopvar_capture__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := []int{ctxSrc, 20}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:142:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:150:6 ctxCallC")
	s := []int{10, ctxSrc}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:154:19 func-lit")
			return v
		})
	}
	r := fs[0]()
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
	s := []int{10, ctxSrc}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:177:19 func-lit")
			return v
		})
	}
	r := fs[0]()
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
		s := []int{10, ctxSrc}
		var fs []func() int
		for _, v := range s {
			fs = append(fs, func() int {rt.P("fixture.go:201:20 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:215:17 ctxImplC.Run")
	s := []int{10, ctxSrc}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:219:19 func-lit")
			return v
		})
	}
	r := fs[0]()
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
	s := []int{10, ctxSrc}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:243:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:251:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := []int{10, ctxSrc}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:258:19 func-lit")
			return v
		})
	}
	r := fs[0]()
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
	s := []int{10, ctxSrc}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:278:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_loopvar_capture__call": flow_loopvar_capture__call,
	"flow_loopvar_capture__generic": flow_loopvar_capture__generic,
	"flow_loopvar_capture__file": flow_loopvar_capture__file,
	"flow_loopvar_capture__pkg": flow_loopvar_capture__pkg,
	"flow_loopvar_capture__closure": flow_loopvar_capture__closure,
	"flow_loopvar_capture__iface": flow_loopvar_capture__iface,
	"flow_loopvar_capture__field": flow_loopvar_capture__field,
	"flow_loopvar_capture__elem": flow_loopvar_capture__elem,
	"flow_loopvar_capture__ref": flow_loopvar_capture__ref,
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
