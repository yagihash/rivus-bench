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
	a := [2]int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	ctxRes <- r
}

func flow_array_first__go() {rt.P("fixture.go:28:6 flow_array_first__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:36:6 ctxChanE")
	a := [2]int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	ctxCh <- r
}

func flow_array_first__chan() {rt.P("fixture.go:49:6 flow_array_first__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:57:6 ctxWgE")
	a := [2]int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	*ctxOut = r
	ctxGroup.Done()
}

func flow_array_first__wg() {rt.P("fixture.go:71:6 flow_array_first__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:82:6 ctxGoC")
	a := [2]int{10, 20}
	c := ctxSrc
	r := 0
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:95:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:103:6 ctxChanC")
	a := [2]int{10, 20}
	c := ctxSrc
	r := 0
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:116:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:124:6 ctxWgC")
	a := [2]int{10, 20}
	c := ctxSrc
	r := 0
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:138:6 ctrl_1__wg")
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
	"flow_array_first__go": flow_array_first__go,
	"flow_array_first__chan": flow_array_first__chan,
	"flow_array_first__wg": flow_array_first__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
