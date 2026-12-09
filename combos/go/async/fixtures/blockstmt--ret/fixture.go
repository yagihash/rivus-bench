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
	{
		x := 20
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	ctxRes <- x
}

func flow_block_outer__go() {rt.P("fixture.go:29:6 flow_block_outer__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:37:6 ctxChanE")
	x := ctxSrc
	{
		x := 20
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	ctxCh <- x
}

func flow_block_outer__chan() {rt.P("fixture.go:51:6 flow_block_outer__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:59:6 ctxWgE")
	x := ctxSrc
	{
		x := 20
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	*ctxOut = x
	ctxGroup.Done()
}

func flow_block_outer__wg() {rt.P("fixture.go:74:6 flow_block_outer__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:85:6 ctxGoC")
	x := 10
	{
		x := ctxSrc
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	ctxRes <- x
}

func ctrl_1__go() {rt.P("fixture.go:99:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:107:6 ctxChanC")
	x := 10
	{
		x := ctxSrc
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	ctxCh <- x
}

func ctrl_1__chan() {rt.P("fixture.go:121:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:129:6 ctxWgC")
	x := 10
	{
		x := ctxSrc
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	*ctxOut = x
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:144:6 ctrl_1__wg")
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
	"flow_block_outer__go": flow_block_outer__go,
	"flow_block_outer__chan": flow_block_outer__chan,
	"flow_block_outer__wg": flow_block_outer__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
