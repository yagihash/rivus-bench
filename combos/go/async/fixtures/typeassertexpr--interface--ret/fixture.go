package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowGetter_flow_assert_interface__go interface{ get() int }

type flowG_flow_assert_interface__go struct{ n int }

func (g flowG_flow_assert_interface__go) get() int {rt.P("fixture.go:19:42 flowG_flow_assert_interface__go.get")
	return g.n
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:23:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__go{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__go)
	r := -5
	if ok {
		r = s.get()
	}
	ctxRes <- r
}

func flow_assert_interface__go() {rt.P("fixture.go:36:6 flow_assert_interface__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowGetter_flow_assert_interface__chan interface{ get() int }

type flowG_flow_assert_interface__chan struct{ n int }

func (g flowG_flow_assert_interface__chan) get() int {rt.P("fixture.go:48:44 flowG_flow_assert_interface__chan.get")
	return g.n
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:52:6 ctxChanE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__chan{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__chan)
	r := -5
	if ok {
		r = s.get()
	}
	ctxCh <- r
}

func flow_assert_interface__chan() {rt.P("fixture.go:65:6 flow_assert_interface__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowGetter_flow_assert_interface__wg interface{ get() int }

type flowG_flow_assert_interface__wg struct{ n int }

func (g flowG_flow_assert_interface__wg) get() int {rt.P("fixture.go:77:42 flowG_flow_assert_interface__wg.get")
	return g.n
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:81:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__wg{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__wg)
	r := -5
	if ok {
		r = s.get()
	}
	*ctxOut = r
	ctxGroup.Done()
}

func flow_assert_interface__wg() {rt.P("fixture.go:95:6 flow_assert_interface__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

type flowGetter_ctrl_1__go interface{ get() int }

type flowG_ctrl_1__go struct{ n int }

func (g flowG_ctrl_1__go) get() int {rt.P("fixture.go:110:27 flowG_ctrl_1__go.get")
	return g.n
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:114:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__go{n: x}
	s, ok := i.(flowGetter_ctrl_1__go)
	r := -5
	if ok {
		r = s.get()
	}
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:127:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowGetter_ctrl_1__chan interface{ get() int }

type flowG_ctrl_1__chan struct{ n int }

func (g flowG_ctrl_1__chan) get() int {rt.P("fixture.go:139:29 flowG_ctrl_1__chan.get")
	return g.n
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:143:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__chan{n: x}
	s, ok := i.(flowGetter_ctrl_1__chan)
	r := -5
	if ok {
		r = s.get()
	}
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:156:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowGetter_ctrl_1__wg interface{ get() int }

type flowG_ctrl_1__wg struct{ n int }

func (g flowG_ctrl_1__wg) get() int {rt.P("fixture.go:168:27 flowG_ctrl_1__wg.get")
	return g.n
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:172:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__wg{n: x}
	s, ok := i.(flowGetter_ctrl_1__wg)
	r := -5
	if ok {
		r = s.get()
	}
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:186:6 ctrl_1__wg")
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
	"flow_assert_interface__go": flow_assert_interface__go,
	"flow_assert_interface__chan": flow_assert_interface__chan,
	"flow_assert_interface__wg": flow_assert_interface__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
