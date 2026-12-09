package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_handoff__go_recv(ch chan int, done chan int) {rt.P("fixture.go:15:6 flow_handoff__go_recv")
	v := <-ch
	done <- v
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:20:6 ctxGoE")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__go_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	ctxRes <- r
}

func flow_handoff__go() {rt.P("fixture.go:34:6 flow_handoff__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func flow_handoff__chan_recv(ch chan int, done chan int) {rt.P("fixture.go:42:6 flow_handoff__chan_recv")
	v := <-ch
	done <- v
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:47:6 ctxChanE")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__chan_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	ctxCh <- r
}

func flow_handoff__chan() {rt.P("fixture.go:61:6 flow_handoff__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func flow_handoff__wg_recv(ch chan int, done chan int) {rt.P("fixture.go:69:6 flow_handoff__wg_recv")
	v := <-ch
	done <- v
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:74:6 ctxWgE")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__wg_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	*ctxOut = r
	ctxGroup.Done()
}

func flow_handoff__wg() {rt.P("fixture.go:89:6 flow_handoff__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctrl_1__go_recv(ch chan int, done chan int) {rt.P("fixture.go:100:6 ctrl_1__go_recv")
	v := <-ch
	done <- v
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:105:6 ctxGoC")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__go_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:119:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctrl_1__chan_recv(ch chan int, done chan int) {rt.P("fixture.go:127:6 ctrl_1__chan_recv")
	v := <-ch
	done <- v
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:132:6 ctxChanC")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__chan_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:146:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctrl_1__wg_recv(ch chan int, done chan int) {rt.P("fixture.go:154:6 ctrl_1__wg_recv")
	v := <-ch
	done <- v
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:159:6 ctxWgC")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__wg_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:174:6 ctrl_1__wg")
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
	"flow_handoff__go": flow_handoff__go,
	"flow_handoff__chan": flow_handoff__chan,
	"flow_handoff__wg": flow_handoff__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
