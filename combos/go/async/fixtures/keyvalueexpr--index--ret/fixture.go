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
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	ctxRes <- r
}

func flow_index_key__go() {rt.P("fixture.go:21:6 flow_index_key__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:29:6 ctxChanE")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	ctxCh <- r
}

func flow_index_key__chan() {rt.P("fixture.go:35:6 flow_index_key__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:43:6 ctxWgE")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	*ctxOut = r
	ctxGroup.Done()
}

func flow_index_key__wg() {rt.P("fixture.go:50:6 flow_index_key__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:61:6 ctxGoC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:67:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:75:6 ctxChanC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:81:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:89:6 ctxWgC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:96:6 ctrl_1__wg")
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
	"flow_index_key__go": flow_index_key__go,
	"flow_index_key__chan": flow_index_key__chan,
	"flow_index_key__wg": flow_index_key__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
