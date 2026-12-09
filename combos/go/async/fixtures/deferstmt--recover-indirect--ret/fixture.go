package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_indirect_recover__go_try() any {rt.P("fixture.go:15:6 flow_indirect_recover__go_try")
	return recover()
}

func flow_indirect_recover__go_indirect(a int) (r int) {rt.P("fixture.go:19:6 flow_indirect_recover__go_indirect")
	defer func() {rt.P("fixture.go:20:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:24:8 func-lit")
		x := flow_indirect_recover__go_try()
		_ = x
	}()
	panic(a)
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:31:6 ctxGoE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__go_indirect(a)
	ctxRes <- r
}

func flow_indirect_recover__go() {rt.P("fixture.go:39:6 flow_indirect_recover__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flow_indirect_recover__chan_try() any {rt.P("fixture.go:47:6 flow_indirect_recover__chan_try")
	return recover()
}

func flow_indirect_recover__chan_indirect(a int) (r int) {rt.P("fixture.go:51:6 flow_indirect_recover__chan_indirect")
	defer func() {rt.P("fixture.go:52:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:56:8 func-lit")
		x := flow_indirect_recover__chan_try()
		_ = x
	}()
	panic(a)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:63:6 ctxChanE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__chan_indirect(a)
	ctxCh <- r
}

func flow_indirect_recover__chan() {rt.P("fixture.go:71:6 flow_indirect_recover__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flow_indirect_recover__wg_try() any {rt.P("fixture.go:79:6 flow_indirect_recover__wg_try")
	return recover()
}

func flow_indirect_recover__wg_indirect(a int) (r int) {rt.P("fixture.go:83:6 flow_indirect_recover__wg_indirect")
	defer func() {rt.P("fixture.go:84:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:88:8 func-lit")
		x := flow_indirect_recover__wg_try()
		_ = x
	}()
	panic(a)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:95:6 ctxWgE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__wg_indirect(a)
	*ctxOut = r
	ctxGroup.Done()
}

func flow_indirect_recover__wg() {rt.P("fixture.go:104:6 flow_indirect_recover__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctrl_1__go_try() any {rt.P("fixture.go:115:6 ctrl_1__go_try")
	return recover()
}

func ctrl_1__go_indirect(a int) (r int) {rt.P("fixture.go:119:6 ctrl_1__go_indirect")
	defer func() {rt.P("fixture.go:120:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:124:8 func-lit")
		x := ctrl_1__go_try()
		_ = x
	}()
	panic(a)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:131:6 ctxGoC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__go_indirect(a)
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:139:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctrl_1__chan_try() any {rt.P("fixture.go:147:6 ctrl_1__chan_try")
	return recover()
}

func ctrl_1__chan_indirect(a int) (r int) {rt.P("fixture.go:151:6 ctrl_1__chan_indirect")
	defer func() {rt.P("fixture.go:152:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:156:8 func-lit")
		x := ctrl_1__chan_try()
		_ = x
	}()
	panic(a)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:163:6 ctxChanC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__chan_indirect(a)
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:171:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctrl_1__wg_try() any {rt.P("fixture.go:179:6 ctrl_1__wg_try")
	return recover()
}

func ctrl_1__wg_indirect(a int) (r int) {rt.P("fixture.go:183:6 ctrl_1__wg_indirect")
	defer func() {rt.P("fixture.go:184:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:188:8 func-lit")
		x := ctrl_1__wg_try()
		_ = x
	}()
	panic(a)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:195:6 ctxWgC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__wg_indirect(a)
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:204:6 ctrl_1__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_indirect_recover__go": flow_indirect_recover__go,
	"flow_indirect_recover__chan": flow_indirect_recover__chan,
	"flow_indirect_recover__wg": flow_indirect_recover__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
