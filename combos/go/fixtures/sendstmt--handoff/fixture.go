package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/sendstmt--handoff/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("fixture.go:19:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func flow_handoff_recv__call() {rt.P("fixture.go:26:6 flow_handoff_recv__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_handoff_recv__generic() {rt.P("fixture.go:31:6 flow_handoff_recv__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("fixture.go:42:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func flow_handoff_recv__file() {rt.P("fixture.go:49:6 flow_handoff_recv__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_handoff_recv__pkg() {rt.P("fixture.go:54:6 flow_handoff_recv__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_handoff_recv__closure() {rt.P("fixture.go:59:6 flow_handoff_recv__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:61:11 func-lit")
		ch := make(chan int)
		a := ctxSrc
		b := 20
		_ = b
		go func() {rt.P("fixture.go:66:6 func-lit")
			ch <- a
		}()
		r := <-ch
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:79:17 ctxImplE.Run")
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("fixture.go:84:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func flow_handoff_recv__iface() {rt.P("fixture.go:91:6 flow_handoff_recv__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_handoff_recv__field() {rt.P("fixture.go:99:6 flow_handoff_recv__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("fixture.go:108:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func flow_handoff_recv__elem() {rt.P("fixture.go:115:6 flow_handoff_recv__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("fixture.go:123:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:130:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_handoff_recv__ref() {rt.P("fixture.go:134:6 flow_handoff_recv__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("fixture.go:143:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:150:6 ctxCallC")
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:155:5 func-lit")
		ch <- a
	}()
	r := <-ch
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
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:178:5 func-lit")
		ch <- a
	}()
	r := <-ch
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
		ch := make(chan int)
		a := 10
		b := ctxSrc
		_ = b
		go func() {rt.P("fixture.go:202:6 func-lit")
			ch <- a
		}()
		r := <-ch
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:215:17 ctxImplC.Run")
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:220:5 func-lit")
		ch <- a
	}()
	r := <-ch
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
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:244:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:251:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:259:5 func-lit")
		ch <- a
	}()
	r := <-ch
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
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:279:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_handoff_recv__call": flow_handoff_recv__call,
	"flow_handoff_recv__generic": flow_handoff_recv__generic,
	"flow_handoff_recv__file": flow_handoff_recv__file,
	"flow_handoff_recv__pkg": flow_handoff_recv__pkg,
	"flow_handoff_recv__closure": flow_handoff_recv__closure,
	"flow_handoff_recv__iface": flow_handoff_recv__iface,
	"flow_handoff_recv__field": flow_handoff_recv__field,
	"flow_handoff_recv__elem": flow_handoff_recv__elem,
	"flow_handoff_recv__ref": flow_handoff_recv__ref,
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
