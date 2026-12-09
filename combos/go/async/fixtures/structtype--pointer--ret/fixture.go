package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_pointer_keep__go_in struct{ v int }

type flow_pointer_keep__go_out struct{ *flow_pointer_keep__go_in }

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:19:6 ctxGoE")
	in := &flow_pointer_keep__go_in{v: ctxSrc}
	o := flow_pointer_keep__go_out{flow_pointer_keep__go_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	ctxRes <- r
}

func flow_pointer_keep__go() {rt.P("fixture.go:32:6 flow_pointer_keep__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flow_pointer_keep__chan_in struct{ v int }

type flow_pointer_keep__chan_out struct{ *flow_pointer_keep__chan_in }

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:44:6 ctxChanE")
	in := &flow_pointer_keep__chan_in{v: ctxSrc}
	o := flow_pointer_keep__chan_out{flow_pointer_keep__chan_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	ctxCh <- r
}

func flow_pointer_keep__chan() {rt.P("fixture.go:57:6 flow_pointer_keep__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flow_pointer_keep__wg_in struct{ v int }

type flow_pointer_keep__wg_out struct{ *flow_pointer_keep__wg_in }

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:69:6 ctxWgE")
	in := &flow_pointer_keep__wg_in{v: ctxSrc}
	o := flow_pointer_keep__wg_out{flow_pointer_keep__wg_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	*ctxOut = r
	ctxGroup.Done()
}

func flow_pointer_keep__wg() {rt.P("fixture.go:83:6 flow_pointer_keep__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

type ctrl_1__go_in struct{ v int }

type ctrl_1__go_out struct{ *ctrl_1__go_in }

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:98:6 ctxGoC")
	in := &ctrl_1__go_in{v: 10}
	o := ctrl_1__go_out{ctrl_1__go_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:111:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type ctrl_1__chan_in struct{ v int }

type ctrl_1__chan_out struct{ *ctrl_1__chan_in }

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:123:6 ctxChanC")
	in := &ctrl_1__chan_in{v: 10}
	o := ctrl_1__chan_out{ctrl_1__chan_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:136:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type ctrl_1__wg_in struct{ v int }

type ctrl_1__wg_out struct{ *ctrl_1__wg_in }

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:148:6 ctxWgC")
	in := &ctrl_1__wg_in{v: 10}
	o := ctrl_1__wg_out{ctrl_1__wg_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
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
	"flow_pointer_keep__go": flow_pointer_keep__go,
	"flow_pointer_keep__chan": flow_pointer_keep__chan,
	"flow_pointer_keep__wg": flow_pointer_keep__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
