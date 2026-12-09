package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_struct_first__go struct{ x, y int }

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:17:6 ctxGoE")
	s := flowPt_flow_struct_first__go{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	ctxRes <- r
}

func flow_struct_first__go() {rt.P("fixture.go:28:6 flow_struct_first__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowPt_flow_struct_first__chan struct{ x, y int }

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:38:6 ctxChanE")
	s := flowPt_flow_struct_first__chan{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	ctxCh <- r
}

func flow_struct_first__chan() {rt.P("fixture.go:49:6 flow_struct_first__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowPt_flow_struct_first__wg struct{ x, y int }

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:59:6 ctxWgE")
	s := flowPt_flow_struct_first__wg{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	*ctxOut = r
	ctxGroup.Done()
}

func flow_struct_first__wg() {rt.P("fixture.go:71:6 flow_struct_first__wg")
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

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:84:6 ctxGoC")
	s := flowPt_ctrl_1__go{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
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

type flowPt_ctrl_1__chan struct{ x, y int }

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:105:6 ctxChanC")
	s := flowPt_ctrl_1__chan{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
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

type flowPt_ctrl_1__wg struct{ x, y int }

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:126:6 ctxWgC")
	s := flowPt_ctrl_1__wg{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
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
	"flow_struct_first__go": flow_struct_first__go,
	"flow_struct_first__chan": flow_struct_first__chan,
	"flow_struct_first__wg": flow_struct_first__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
