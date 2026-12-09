package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_embedded_receiver__go_get interface{ get() int }

type flow_embedded_receiver__go_impl struct{ n int }

func (x flow_embedded_receiver__go_impl) get() int {rt.P("fixture.go:19:42 flow_embedded_receiver__go_impl.get")
	return x.n
}

type flow_embedded_receiver__go_holder struct{ flow_embedded_receiver__go_get }

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:25:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__go_holder{flow_embedded_receiver__go_get: flow_embedded_receiver__go_impl{n: x}}
	r := h.get()
	ctxRes <- r
}

func flow_embedded_receiver__go() {rt.P("fixture.go:34:6 flow_embedded_receiver__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flow_embedded_receiver__chan_get interface{ get() int }

type flow_embedded_receiver__chan_impl struct{ n int }

func (x flow_embedded_receiver__chan_impl) get() int {rt.P("fixture.go:46:44 flow_embedded_receiver__chan_impl.get")
	return x.n
}

type flow_embedded_receiver__chan_holder struct{ flow_embedded_receiver__chan_get }

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:52:6 ctxChanE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__chan_holder{flow_embedded_receiver__chan_get: flow_embedded_receiver__chan_impl{n: x}}
	r := h.get()
	ctxCh <- r
}

func flow_embedded_receiver__chan() {rt.P("fixture.go:61:6 flow_embedded_receiver__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flow_embedded_receiver__wg_get interface{ get() int }

type flow_embedded_receiver__wg_impl struct{ n int }

func (x flow_embedded_receiver__wg_impl) get() int {rt.P("fixture.go:73:42 flow_embedded_receiver__wg_impl.get")
	return x.n
}

type flow_embedded_receiver__wg_holder struct{ flow_embedded_receiver__wg_get }

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:79:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__wg_holder{flow_embedded_receiver__wg_get: flow_embedded_receiver__wg_impl{n: x}}
	r := h.get()
	*ctxOut = r
	ctxGroup.Done()
}

func flow_embedded_receiver__wg() {rt.P("fixture.go:89:6 flow_embedded_receiver__wg")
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

type ctrl_1__go_impl struct{ n int }

func (x ctrl_1__go_impl) get() int {rt.P("fixture.go:104:26 ctrl_1__go_impl.get")
	return x.n
}

type ctrl_1__go_holder struct{ ctrl_1__go_get }

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:110:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__go_holder{ctrl_1__go_get: ctrl_1__go_impl{n: x}}
	r := h.get()
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:119:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type ctrl_1__chan_get interface{ get() int }

type ctrl_1__chan_impl struct{ n int }

func (x ctrl_1__chan_impl) get() int {rt.P("fixture.go:131:28 ctrl_1__chan_impl.get")
	return x.n
}

type ctrl_1__chan_holder struct{ ctrl_1__chan_get }

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:137:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__chan_holder{ctrl_1__chan_get: ctrl_1__chan_impl{n: x}}
	r := h.get()
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:146:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type ctrl_1__wg_get interface{ get() int }

type ctrl_1__wg_impl struct{ n int }

func (x ctrl_1__wg_impl) get() int {rt.P("fixture.go:158:26 ctrl_1__wg_impl.get")
	return x.n
}

type ctrl_1__wg_holder struct{ ctrl_1__wg_get }

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:164:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__wg_holder{ctrl_1__wg_get: ctrl_1__wg_impl{n: x}}
	r := h.get()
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
	"flow_embedded_receiver__go": flow_embedded_receiver__go,
	"flow_embedded_receiver__chan": flow_embedded_receiver__chan,
	"flow_embedded_receiver__wg": flow_embedded_receiver__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
