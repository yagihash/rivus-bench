package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowBox[T any] struct {
	v T
	w T
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:20:6 ctxGoE")
	x := ctxSrc
	y := 20
	b := flowBox[int]{v: x, w: y}
	r := b.v
	ctxRes <- r
}

func flow_generic_field__go() {rt.P("fixture.go:28:6 flow_generic_field__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:36:6 ctxChanE")
	x := ctxSrc
	y := 20
	b := flowBox[int]{v: x, w: y}
	r := b.v
	ctxCh <- r
}

func flow_generic_field__chan() {rt.P("fixture.go:44:6 flow_generic_field__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:52:6 ctxWgE")
	x := ctxSrc
	y := 20
	b := flowBox[int]{v: x, w: y}
	r := b.v
	*ctxOut = r
	ctxGroup.Done()
}

func flow_generic_field__wg() {rt.P("fixture.go:61:6 flow_generic_field__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:72:6 ctxGoC")
	x := 10
	y := ctxSrc
	b := flowBox[int]{v: x, w: y}
	r := b.v
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:80:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:88:6 ctxChanC")
	x := 10
	y := ctxSrc
	b := flowBox[int]{v: x, w: y}
	r := b.v
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:96:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:104:6 ctxWgC")
	x := 10
	y := ctxSrc
	b := flowBox[int]{v: x, w: y}
	r := b.v
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:113:6 ctrl_1__wg")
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
	"flow_generic_field__go": flow_generic_field__go,
	"flow_generic_field__chan": flow_generic_field__chan,
	"flow_generic_field__wg": flow_generic_field__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
