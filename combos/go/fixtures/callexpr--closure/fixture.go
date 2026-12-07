package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:15:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	sink(r)
}

func flow_closure_capture__call() {rt.P("fixture.go:25:6 flow_closure_capture__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_closure_capture__generic() {rt.P("fixture.go:30:6 flow_closure_capture__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:35:6 ctxGenE")
	ctxSrc := int(ctxP)
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:38:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	sink(r)
}

func flow_closure_capture__closure() {rt.P("fixture.go:48:6 flow_closure_capture__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:50:11 func-lit")
		k := ctxSrc
		f := func(n int) int {rt.P("fixture.go:52:8 func-lit")
			return n + k
		}
		n := 20
		u := 30
		_ = u
		r := f(n)
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:68:17 ctxImplE.Run")
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:70:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	sink(r)
}

func flow_closure_capture__iface() {rt.P("fixture.go:80:6 flow_closure_capture__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_closure_capture__field() {rt.P("fixture.go:88:6 flow_closure_capture__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:94:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	sink(r)
}

func flow_closure_capture__elem() {rt.P("fixture.go:104:6 flow_closure_capture__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:109:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:119:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_closure_capture__ref() {rt.P("fixture.go:123:6 flow_closure_capture__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	k := ctxSrc
	f := func(n int) int {rt.P("fixture.go:129:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:139:6 ctxCallC")
	k := 10
	f := func(n int) int {rt.P("fixture.go:141:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:151:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:156:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:161:6 ctxGenC")
	ctxSrc := int(ctxP)
	k := 10
	f := func(n int) int {rt.P("fixture.go:164:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	sink(r)
}

func ctrl_1__closure() {rt.P("fixture.go:174:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:176:11 func-lit")
		k := 10
		f := func(n int) int {rt.P("fixture.go:178:8 func-lit")
			return n + k
		}
		n := 20
		u := ctxSrc
		_ = u
		r := f(n)
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:194:17 ctxImplC.Run")
	k := 10
	f := func(n int) int {rt.P("fixture.go:196:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:206:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:214:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	k := 10
	f := func(n int) int {rt.P("fixture.go:220:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:230:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	k := 10
	f := func(n int) int {rt.P("fixture.go:235:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:245:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:249:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	k := 10
	f := func(n int) int {rt.P("fixture.go:255:7 func-lit")
		return n + k
	}
	n := 20
	u := ctxSrc
	_ = u
	r := f(n)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_closure_capture__call": flow_closure_capture__call,
	"flow_closure_capture__generic": flow_closure_capture__generic,
	"flow_closure_capture__closure": flow_closure_capture__closure,
	"flow_closure_capture__iface": flow_closure_capture__iface,
	"flow_closure_capture__field": flow_closure_capture__field,
	"flow_closure_capture__elem": flow_closure_capture__elem,
	"flow_closure_capture__ref": flow_closure_capture__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
