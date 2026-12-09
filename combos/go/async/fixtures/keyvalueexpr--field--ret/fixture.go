package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_field_key__go struct{ x, y int }

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:17:6 ctxGoE")
	s := flowPt_flow_field_key__go{y: ctxSrc, x: 20}
	r := s.y
	ctxRes <- r
}

func flow_field_key__go() {rt.P("fixture.go:23:6 flow_field_key__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowPt_flow_field_key__chan struct{ x, y int }

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:33:6 ctxChanE")
	s := flowPt_flow_field_key__chan{y: ctxSrc, x: 20}
	r := s.y
	ctxCh <- r
}

func flow_field_key__chan() {rt.P("fixture.go:39:6 flow_field_key__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowPt_flow_field_key__wg struct{ x, y int }

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:49:6 ctxWgE")
	s := flowPt_flow_field_key__wg{y: ctxSrc, x: 20}
	r := s.y
	*ctxOut = r
	ctxGroup.Done()
}

func flow_field_key__wg() {rt.P("fixture.go:56:6 flow_field_key__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

type flowPt_ctrl_1__go struct{ x, y int }

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:69:6 ctxGoC")
	s := flowPt_ctrl_1__go{y: 10, x: ctxSrc}
	r := s.y
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:75:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowPt_ctrl_1__chan struct{ x, y int }

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:85:6 ctxChanC")
	s := flowPt_ctrl_1__chan{y: 10, x: ctxSrc}
	r := s.y
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:91:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowPt_ctrl_1__wg struct{ x, y int }

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:101:6 ctxWgC")
	s := flowPt_ctrl_1__wg{y: 10, x: ctxSrc}
	r := s.y
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:108:6 ctrl_1__wg")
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
	"flow_field_key__go": flow_field_key__go,
	"flow_field_key__chan": flow_field_key__chan,
	"flow_field_key__wg": flow_field_key__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
