package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("fixture.go:18:5 func-lit")
		ch <- a
	}()
	r := <-ch
	return r
}

func flow_handoff_recv__call() {rt.P("fixture.go:25:6 flow_handoff_recv__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_handoff_recv__generic() {rt.P("fixture.go:31:6 flow_handoff_recv__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:37:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("fixture.go:43:5 func-lit")
		ch <- a
	}()
	r := <-ch
	return r
}

func flow_handoff_recv__closure() {rt.P("fixture.go:50:6 flow_handoff_recv__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:52:11 func-lit")
		ch := make(chan int)
		a := ctxSrc
		b := 20
		_ = b
		go func() {rt.P("fixture.go:57:6 func-lit")
			ch <- a
		}()
		r := <-ch
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:71:17 ctxImplE.Run")
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("fixture.go:76:5 func-lit")
		ch <- a
	}()
	r := <-ch
	return r
}

func flow_handoff_recv__iface() {rt.P("fixture.go:83:6 flow_handoff_recv__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:92:22 ctxBoxE.Run")
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("fixture.go:97:5 func-lit")
		ch <- a
	}()
	r := <-ch
	ctxB.f = r
}

func flow_handoff_recv__field() {rt.P("fixture.go:104:6 flow_handoff_recv__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:112:6 ctxElemE")
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("fixture.go:117:5 func-lit")
		ch <- a
	}()
	r := <-ch
	return []int{r}
}

func flow_handoff_recv__elem() {rt.P("fixture.go:124:6 flow_handoff_recv__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:131:6 ctxOutE")
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("fixture.go:136:5 func-lit")
		ch <- a
	}()
	r := <-ch
	*ctxO = r
}

func flow_handoff_recv__ref() {rt.P("fixture.go:143:6 flow_handoff_recv__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:151:6 ctxCallC")
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:156:5 func-lit")
		ch <- a
	}()
	r := <-ch
	return r
}

func ctrl_1__call() {rt.P("fixture.go:163:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:169:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:175:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:181:5 func-lit")
		ch <- a
	}()
	r := <-ch
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:188:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:190:11 func-lit")
		ch := make(chan int)
		a := 10
		b := ctxSrc
		_ = b
		go func() {rt.P("fixture.go:195:6 func-lit")
			ch <- a
		}()
		r := <-ch
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:209:17 ctxImplC.Run")
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:214:5 func-lit")
		ch <- a
	}()
	r := <-ch
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:221:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:230:22 ctxBoxC.Run")
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:235:5 func-lit")
		ch <- a
	}()
	r := <-ch
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:242:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:250:6 ctxElemC")
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:255:5 func-lit")
		ch <- a
	}()
	r := <-ch
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:262:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:269:6 ctxOutC")
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:274:5 func-lit")
		ch <- a
	}()
	r := <-ch
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:281:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_handoff_recv__call": flow_handoff_recv__call,
	"flow_handoff_recv__generic": flow_handoff_recv__generic,
	"flow_handoff_recv__closure": flow_handoff_recv__closure,
	"flow_handoff_recv__iface": flow_handoff_recv__iface,
	"flow_handoff_recv__field": flow_handoff_recv__field,
	"flow_handoff_recv__elem": flow_handoff_recv__elem,
	"flow_handoff_recv__ref": flow_handoff_recv__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
