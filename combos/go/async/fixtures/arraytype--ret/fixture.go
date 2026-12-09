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
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	ctxRes <- b[0]
}

func flow_array_copy__go() {rt.P("fixture.go:22:6 flow_array_copy__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:30:6 ctxChanE")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	ctxCh <- b[0]
}

func flow_array_copy__chan() {rt.P("fixture.go:37:6 flow_array_copy__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:45:6 ctxWgE")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	*ctxOut = b[0]
	ctxGroup.Done()
}

func flow_array_copy__wg() {rt.P("fixture.go:53:6 flow_array_copy__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:64:6 ctxGoC")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	ctxRes <- b[0]
}

func ctrl_1__go() {rt.P("fixture.go:71:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:79:6 ctxChanC")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	ctxCh <- b[0]
}

func ctrl_1__chan() {rt.P("fixture.go:86:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:94:6 ctxWgC")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	*ctxOut = b[0]
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:102:6 ctrl_1__wg")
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
	"flow_array_copy__go": flow_array_copy__go,
	"flow_array_copy__chan": flow_array_copy__chan,
	"flow_array_copy__wg": flow_array_copy__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
