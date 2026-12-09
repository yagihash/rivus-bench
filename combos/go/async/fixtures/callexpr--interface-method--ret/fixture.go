package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAdderflow_iface_receiver__go interface{ add(n int) int }

type flowImplflow_iface_receiver__go struct{ base int }

func (a flowImplflow_iface_receiver__go) add(n int) int {rt.P("fixture.go:19:42 flowImplflow_iface_receiver__go.add")
	return a.base + n
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:23:6 ctxGoE")
	var s flowAdderflow_iface_receiver__go = flowImplflow_iface_receiver__go{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	ctxRes <- r
}

func flow_iface_receiver__go() {rt.P("fixture.go:32:6 flow_iface_receiver__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowAdderflow_iface_receiver__chan interface{ add(n int) int }

type flowImplflow_iface_receiver__chan struct{ base int }

func (a flowImplflow_iface_receiver__chan) add(n int) int {rt.P("fixture.go:44:44 flowImplflow_iface_receiver__chan.add")
	return a.base + n
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:48:6 ctxChanE")
	var s flowAdderflow_iface_receiver__chan = flowImplflow_iface_receiver__chan{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	ctxCh <- r
}

func flow_iface_receiver__chan() {rt.P("fixture.go:57:6 flow_iface_receiver__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowAdderflow_iface_receiver__wg interface{ add(n int) int }

type flowImplflow_iface_receiver__wg struct{ base int }

func (a flowImplflow_iface_receiver__wg) add(n int) int {rt.P("fixture.go:69:42 flowImplflow_iface_receiver__wg.add")
	return a.base + n
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:73:6 ctxWgE")
	var s flowAdderflow_iface_receiver__wg = flowImplflow_iface_receiver__wg{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	*ctxOut = r
	ctxGroup.Done()
}

func flow_iface_receiver__wg() {rt.P("fixture.go:83:6 flow_iface_receiver__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

type flowAdderctrl_1__go interface{ add(n int) int }

type flowImplctrl_1__go struct{ base int }

func (a flowImplctrl_1__go) add(n int) int {rt.P("fixture.go:98:29 flowImplctrl_1__go.add")
	return a.base + n
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:102:6 ctxGoC")
	var s flowAdderctrl_1__go = flowImplctrl_1__go{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:111:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flowAdderctrl_1__chan interface{ add(n int) int }

type flowImplctrl_1__chan struct{ base int }

func (a flowImplctrl_1__chan) add(n int) int {rt.P("fixture.go:123:31 flowImplctrl_1__chan.add")
	return a.base + n
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:127:6 ctxChanC")
	var s flowAdderctrl_1__chan = flowImplctrl_1__chan{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:136:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flowAdderctrl_1__wg interface{ add(n int) int }

type flowImplctrl_1__wg struct{ base int }

func (a flowImplctrl_1__wg) add(n int) int {rt.P("fixture.go:148:29 flowImplctrl_1__wg.add")
	return a.base + n
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:152:6 ctxWgC")
	var s flowAdderctrl_1__wg = flowImplctrl_1__wg{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:162:6 ctrl_1__wg")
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
	"flow_iface_receiver__go": flow_iface_receiver__go,
	"flow_iface_receiver__chan": flow_iface_receiver__chan,
	"flow_iface_receiver__wg": flow_iface_receiver__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
