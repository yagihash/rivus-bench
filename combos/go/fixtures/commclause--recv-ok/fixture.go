package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/commclause--recv-ok/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func flow_recv_ok_value__call() {rt.P("fixture.go:36:6 flow_recv_ok_value__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_recv_ok_value__generic() {rt.P("fixture.go:41:6 flow_recv_ok_value__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:46:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func flow_recv_ok_value__file() {rt.P("fixture.go:69:6 flow_recv_ok_value__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_recv_ok_value__pkg() {rt.P("fixture.go:74:6 flow_recv_ok_value__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_recv_ok_value__closure() {rt.P("fixture.go:79:6 flow_recv_ok_value__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:81:11 func-lit")
		ch := make(chan int, 1)
		a := ctxSrc
		b := 20
		u := 30
		_ = u
		if rt.D() {
			ch <- a
		}
		close(ch)
		r := 0
		select {
		case v, ok := <-ch:
			if ok {
				r = v
			} else {
				r = b
			}
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:109:17 ctxImplE.Run")
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func flow_recv_ok_value__iface() {rt.P("fixture.go:131:6 flow_recv_ok_value__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_recv_ok_value__field() {rt.P("fixture.go:139:6 flow_recv_ok_value__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func flow_recv_ok_value__elem() {rt.P("fixture.go:165:6 flow_recv_ok_value__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:190:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_recv_ok_value__ref() {rt.P("fixture.go:194:6 flow_recv_ok_value__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:220:6 ctxCallC")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:242:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:247:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:252:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:275:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:280:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:285:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:287:11 func-lit")
		ch := make(chan int, 1)
		a := 10
		b := 20
		u := ctxSrc
		_ = u
		if rt.D() {
			ch <- a
		}
		close(ch)
		r := 0
		select {
		case v, ok := <-ch:
			if ok {
				r = v
			} else {
				r = b
			}
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:315:17 ctxImplC.Run")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:337:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:345:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:371:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:396:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:400:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:426:6 ctxCallSE")
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

func flow_recv_ok_value_string__call() {rt.P("fixture.go:448:6 flow_recv_ok_value_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_recv_ok_value_string__generic() {rt.P("fixture.go:453:6 flow_recv_ok_value_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:458:6 ctxGenSE")
	ctxSrc := string(ctxP)
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

func flow_recv_ok_value_string__file() {rt.P("fixture.go:481:6 flow_recv_ok_value_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_recv_ok_value_string__pkg() {rt.P("fixture.go:486:6 flow_recv_ok_value_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_recv_ok_value_string__closure() {rt.P("fixture.go:491:6 flow_recv_ok_value_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:493:11 func-lit")
		ch := make(chan string, 1)
		a := ctxSrc
		b := "c20"
		u := "c30"
		_ = u
		if rt.D() {
			ch <- a
		}
		close(ch)
		r := ""
		select {
		case v, ok := <-ch:
			if ok {
				r = v
			} else {
				r = b
			}
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:521:18 ctxImplSE.Run")
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

func flow_recv_ok_value_string__iface() {rt.P("fixture.go:543:6 flow_recv_ok_value_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_recv_ok_value_string__field() {rt.P("fixture.go:551:6 flow_recv_ok_value_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

func flow_recv_ok_value_string__elem() {rt.P("fixture.go:577:6 flow_recv_ok_value_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:602:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_recv_ok_value_string__ref() {rt.P("fixture.go:606:6 flow_recv_ok_value_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:632:6 ctxCallSC")
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:654:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:659:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:664:6 ctxGenSC")
	ctxSrc := string(ctxP)
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:687:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:692:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:697:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:699:11 func-lit")
		ch := make(chan string, 1)
		a := "c10"
		b := "c20"
		u := ctxSrc
		_ = u
		if rt.D() {
			ch <- a
		}
		close(ch)
		r := ""
		select {
		case v, ok := <-ch:
			if ok {
				r = v
			} else {
				r = b
			}
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:727:18 ctxImplSC.Run")
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:749:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:757:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:783:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:808:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:812:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_recv_ok_value__call": flow_recv_ok_value__call,
	"flow_recv_ok_value__generic": flow_recv_ok_value__generic,
	"flow_recv_ok_value__file": flow_recv_ok_value__file,
	"flow_recv_ok_value__pkg": flow_recv_ok_value__pkg,
	"flow_recv_ok_value__closure": flow_recv_ok_value__closure,
	"flow_recv_ok_value__iface": flow_recv_ok_value__iface,
	"flow_recv_ok_value__field": flow_recv_ok_value__field,
	"flow_recv_ok_value__elem": flow_recv_ok_value__elem,
	"flow_recv_ok_value__ref": flow_recv_ok_value__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_recv_ok_value_string__call": flow_recv_ok_value_string__call,
	"flow_recv_ok_value_string__generic": flow_recv_ok_value_string__generic,
	"flow_recv_ok_value_string__file": flow_recv_ok_value_string__file,
	"flow_recv_ok_value_string__pkg": flow_recv_ok_value_string__pkg,
	"flow_recv_ok_value_string__closure": flow_recv_ok_value_string__closure,
	"flow_recv_ok_value_string__iface": flow_recv_ok_value_string__iface,
	"flow_recv_ok_value_string__field": flow_recv_ok_value_string__field,
	"flow_recv_ok_value_string__elem": flow_recv_ok_value_string__elem,
	"flow_recv_ok_value_string__ref": flow_recv_ok_value_string__ref,
	"ctrl_2__call": ctrl_2__call,
	"ctrl_2__generic": ctrl_2__generic,
	"ctrl_2__file": ctrl_2__file,
	"ctrl_2__pkg": ctrl_2__pkg,
	"ctrl_2__closure": ctrl_2__closure,
	"ctrl_2__iface": ctrl_2__iface,
	"ctrl_2__field": ctrl_2__field,
	"ctrl_2__elem": ctrl_2__elem,
	"ctrl_2__ref": ctrl_2__ref,
}
