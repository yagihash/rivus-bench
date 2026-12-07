package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/funclit--call/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	x := 20
	set := func(n int) {rt.P("fixture.go:16:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func flow_call_store__call() {rt.P("fixture.go:26:6 flow_call_store__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_call_store__generic() {rt.P("fixture.go:31:6 flow_call_store__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 20
	set := func(n int) {rt.P("fixture.go:39:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func flow_call_store__file() {rt.P("fixture.go:49:6 flow_call_store__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_call_store__pkg() {rt.P("fixture.go:54:6 flow_call_store__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_call_store__closure() {rt.P("fixture.go:59:6 flow_call_store__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:61:11 func-lit")
		x := 20
		set := func(n int) {rt.P("fixture.go:63:10 func-lit")
			x = n
		}
		n := ctxSrc
		u := 30
		_ = u
		set(n)
		sink(x)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:79:17 ctxImplE.Run")
	x := 20
	set := func(n int) {rt.P("fixture.go:81:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func flow_call_store__iface() {rt.P("fixture.go:91:6 flow_call_store__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_call_store__field() {rt.P("fixture.go:99:6 flow_call_store__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 20
	set := func(n int) {rt.P("fixture.go:105:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func flow_call_store__elem() {rt.P("fixture.go:115:6 flow_call_store__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 20
	set := func(n int) {rt.P("fixture.go:120:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:130:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_call_store__ref() {rt.P("fixture.go:134:6 flow_call_store__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 20
	set := func(n int) {rt.P("fixture.go:140:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:150:6 ctxCallC")
	x := 20
	set := func(n int) {rt.P("fixture.go:152:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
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
	x := 20
	set := func(n int) {rt.P("fixture.go:175:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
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
		x := 20
		set := func(n int) {rt.P("fixture.go:199:10 func-lit")
			x = n
		}
		n := 10
		u := ctxSrc
		_ = u
		set(n)
		sink(x)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:215:17 ctxImplC.Run")
	x := 20
	set := func(n int) {rt.P("fixture.go:217:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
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
	x := 20
	set := func(n int) {rt.P("fixture.go:241:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
}

func ctrl_1__elem() {rt.P("fixture.go:251:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 20
	set := func(n int) {rt.P("fixture.go:256:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:266:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:270:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 20
	set := func(n int) {rt.P("fixture.go:276:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
}

var flowVariants = map[string]func(){
	"flow_call_store__call": flow_call_store__call,
	"flow_call_store__generic": flow_call_store__generic,
	"flow_call_store__file": flow_call_store__file,
	"flow_call_store__pkg": flow_call_store__pkg,
	"flow_call_store__closure": flow_call_store__closure,
	"flow_call_store__iface": flow_call_store__iface,
	"flow_call_store__field": flow_call_store__field,
	"flow_call_store__elem": flow_call_store__elem,
	"flow_call_store__ref": flow_call_store__ref,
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
