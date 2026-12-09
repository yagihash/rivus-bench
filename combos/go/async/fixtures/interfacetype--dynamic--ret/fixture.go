package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_dynamic_first__go_get interface{ get() int }

type flow_dynamic_first__go_x struct{ n int }

func (x flow_dynamic_first__go_x) get() int {rt.P("fixture.go:19:35 flow_dynamic_first__go_x.get")
	return x.n
}

type flow_dynamic_first__go_y struct{ n int }

func (y flow_dynamic_first__go_y) get() int {rt.P("fixture.go:25:35 flow_dynamic_first__go_y.get")
	return y.n + -5
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:29:6 ctxGoE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__go_get = flow_dynamic_first__go_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__go_y{n: y}
	}
	r := i.get()
	ctxRes <- r
}

func flow_dynamic_first__go() {rt.P("fixture.go:42:6 flow_dynamic_first__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flow_dynamic_first__chan_get interface{ get() int }

type flow_dynamic_first__chan_x struct{ n int }

func (x flow_dynamic_first__chan_x) get() int {rt.P("fixture.go:54:37 flow_dynamic_first__chan_x.get")
	return x.n
}

type flow_dynamic_first__chan_y struct{ n int }

func (y flow_dynamic_first__chan_y) get() int {rt.P("fixture.go:60:37 flow_dynamic_first__chan_y.get")
	return y.n + -5
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:64:6 ctxChanE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__chan_get = flow_dynamic_first__chan_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__chan_y{n: y}
	}
	r := i.get()
	ctxCh <- r
}

func flow_dynamic_first__chan() {rt.P("fixture.go:77:6 flow_dynamic_first__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flow_dynamic_first__wg_get interface{ get() int }

type flow_dynamic_first__wg_x struct{ n int }

func (x flow_dynamic_first__wg_x) get() int {rt.P("fixture.go:89:35 flow_dynamic_first__wg_x.get")
	return x.n
}

type flow_dynamic_first__wg_y struct{ n int }

func (y flow_dynamic_first__wg_y) get() int {rt.P("fixture.go:95:35 flow_dynamic_first__wg_y.get")
	return y.n + -5
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:99:6 ctxWgE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__wg_get = flow_dynamic_first__wg_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__wg_y{n: y}
	}
	r := i.get()
	*ctxOut = r
	ctxGroup.Done()
}

func flow_dynamic_first__wg() {rt.P("fixture.go:113:6 flow_dynamic_first__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

type ctrl_1__go_get interface{ get() int }

type ctrl_1__go_x struct{ n int }

func (x ctrl_1__go_x) get() int {rt.P("fixture.go:128:23 ctrl_1__go_x.get")
	return x.n
}

type ctrl_1__go_y struct{ n int }

func (y ctrl_1__go_y) get() int {rt.P("fixture.go:134:23 ctrl_1__go_y.get")
	return y.n + -5
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:138:6 ctxGoC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__go_get = ctrl_1__go_x{n: x}
	if rt.D() {
		i = ctrl_1__go_y{n: y}
	}
	r := i.get()
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:151:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type ctrl_1__chan_get interface{ get() int }

type ctrl_1__chan_x struct{ n int }

func (x ctrl_1__chan_x) get() int {rt.P("fixture.go:163:25 ctrl_1__chan_x.get")
	return x.n
}

type ctrl_1__chan_y struct{ n int }

func (y ctrl_1__chan_y) get() int {rt.P("fixture.go:169:25 ctrl_1__chan_y.get")
	return y.n + -5
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:173:6 ctxChanC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__chan_get = ctrl_1__chan_x{n: x}
	if rt.D() {
		i = ctrl_1__chan_y{n: y}
	}
	r := i.get()
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:186:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type ctrl_1__wg_get interface{ get() int }

type ctrl_1__wg_x struct{ n int }

func (x ctrl_1__wg_x) get() int {rt.P("fixture.go:198:23 ctrl_1__wg_x.get")
	return x.n
}

type ctrl_1__wg_y struct{ n int }

func (y ctrl_1__wg_y) get() int {rt.P("fixture.go:204:23 ctrl_1__wg_y.get")
	return y.n + -5
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:208:6 ctxWgC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__wg_get = ctrl_1__wg_x{n: x}
	if rt.D() {
		i = ctrl_1__wg_y{n: y}
	}
	r := i.get()
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:222:6 ctrl_1__wg")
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
	"flow_dynamic_first__go": flow_dynamic_first__go,
	"flow_dynamic_first__chan": flow_dynamic_first__chan,
	"flow_dynamic_first__wg": flow_dynamic_first__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
