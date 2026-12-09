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
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	ctxRes <- r
}

func flow_delete_rest__go() {rt.P("fixture.go:22:6 flow_delete_rest__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:30:6 ctxChanE")
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	ctxCh <- r
}

func flow_delete_rest__chan() {rt.P("fixture.go:37:6 flow_delete_rest__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:45:6 ctxWgE")
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	*ctxOut = r
	ctxGroup.Done()
}

func flow_delete_rest__wg() {rt.P("fixture.go:53:6 flow_delete_rest__wg")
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
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:71:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:79:6 ctxChanC")
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:86:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:94:6 ctxWgC")
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	*ctxOut = r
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
	"flow_delete_rest__go": flow_delete_rest__go,
	"flow_delete_rest__chan": flow_delete_rest__chan,
	"flow_delete_rest__wg": flow_delete_rest__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
