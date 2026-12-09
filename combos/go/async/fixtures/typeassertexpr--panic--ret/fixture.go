package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:15:6 ctxGoE")
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	ctxRes <- v
}

func flow_assert_single__go() {rt.P("fixture.go:25:6 flow_assert_single__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:33:6 ctxChanE")
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	ctxCh <- v
}

func flow_assert_single__chan() {rt.P("fixture.go:43:6 flow_assert_single__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:51:6 ctxWgE")
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	*ctxOut = v
	ctxGroup.Done()
}

func flow_assert_single__wg() {rt.P("fixture.go:62:6 flow_assert_single__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:73:6 ctxGoC")
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	ctxRes <- v
}

func ctrl_1__go() {rt.P("fixture.go:83:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:91:6 ctxChanC")
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	ctxCh <- v
}

func ctrl_1__chan() {rt.P("fixture.go:101:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:109:6 ctxWgC")
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	*ctxOut = v
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:120:6 ctrl_1__wg")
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
	"flow_assert_single__go": flow_assert_single__go,
	"flow_assert_single__chan": flow_assert_single__chan,
	"flow_assert_single__wg": flow_assert_single__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
