package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
	x := 20
	set := func(n int) {rt.P("fixture.go:15:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func flow_call_store__call() {rt.P("fixture.go:25:6 flow_call_store__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_call_store__generic() {rt.P("fixture.go:30:6 flow_call_store__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:35:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 20
	set := func(n int) {rt.P("fixture.go:38:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func flow_call_store__closure() {rt.P("fixture.go:48:6 flow_call_store__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:50:11 func-lit")
		x := 20
		set := func(n int) {rt.P("fixture.go:52:10 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:68:17 ctxImplE.Run")
	x := 20
	set := func(n int) {rt.P("fixture.go:70:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func flow_call_store__iface() {rt.P("fixture.go:80:6 flow_call_store__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_call_store__field() {rt.P("fixture.go:88:6 flow_call_store__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 20
	set := func(n int) {rt.P("fixture.go:94:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func flow_call_store__elem() {rt.P("fixture.go:104:6 flow_call_store__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 20
	set := func(n int) {rt.P("fixture.go:109:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:119:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_call_store__ref() {rt.P("fixture.go:123:6 flow_call_store__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 20
	set := func(n int) {rt.P("fixture.go:129:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:139:6 ctxCallC")
	x := 20
	set := func(n int) {rt.P("fixture.go:141:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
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
	x := 20
	set := func(n int) {rt.P("fixture.go:164:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
}

func ctrl_1__closure() {rt.P("fixture.go:174:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:176:11 func-lit")
		x := 20
		set := func(n int) {rt.P("fixture.go:178:10 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:194:17 ctxImplC.Run")
	x := 20
	set := func(n int) {rt.P("fixture.go:196:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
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
	x := 20
	set := func(n int) {rt.P("fixture.go:220:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
}

func ctrl_1__elem() {rt.P("fixture.go:230:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 20
	set := func(n int) {rt.P("fixture.go:235:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:245:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:249:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 20
	set := func(n int) {rt.P("fixture.go:255:9 func-lit")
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
	"flow_call_store__closure": flow_call_store__closure,
	"flow_call_store__iface": flow_call_store__iface,
	"flow_call_store__field": flow_call_store__field,
	"flow_call_store__elem": flow_call_store__elem,
	"flow_call_store__ref": flow_call_store__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
