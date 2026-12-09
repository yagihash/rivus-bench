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
	s := []int{10, ctxSrc}
	t := s[1:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	ctxRes <- r
}

func flow_two_keep__go() {rt.P("fixture.go:26:6 flow_two_keep__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:34:6 ctxChanE")
	s := []int{10, ctxSrc}
	t := s[1:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	ctxCh <- r
}

func flow_two_keep__chan() {rt.P("fixture.go:45:6 flow_two_keep__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:53:6 ctxWgE")
	s := []int{10, ctxSrc}
	t := s[1:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	*ctxOut = r
	ctxGroup.Done()
}

func flow_two_keep__wg() {rt.P("fixture.go:65:6 flow_two_keep__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:76:6 ctxGoC")
	s := []int{ctxSrc, 20}
	t := s[1:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:87:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:95:6 ctxChanC")
	s := []int{ctxSrc, 20}
	t := s[1:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:106:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:114:6 ctxWgC")
	s := []int{ctxSrc, 20}
	t := s[1:]
	c := 30
	if rt.D() {
		t[0] = c
	}
	r := s[1]
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:126:6 ctrl_1__wg")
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
	"flow_two_keep__go": flow_two_keep__go,
	"flow_two_keep__chan": flow_two_keep__chan,
	"flow_two_keep__wg": flow_two_keep__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
