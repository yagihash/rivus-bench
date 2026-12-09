package main

import (
	"errors"
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_as_chain__go_n struct{ n int }

func (e flow_as_chain__go_n) Error() string {rt.P("fixture.go:18:30 flow_as_chain__go_n.Error")
	return "n"
}

type flow_as_chain__go_w struct{ inner error }

func (w flow_as_chain__go_w) Error() string {rt.P("fixture.go:24:30 flow_as_chain__go_w.Error")
	return "w"
}

func (w flow_as_chain__go_w) Unwrap() error {rt.P("fixture.go:28:30 flow_as_chain__go_w.Unwrap")
	return w.inner
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:32:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__go_n{n: x}
	w := flow_as_chain__go_w{inner: inner}
	var target flow_as_chain__go_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	ctxRes <- r
}

func flow_as_chain__go() {rt.P("fixture.go:45:6 flow_as_chain__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flow_as_chain__chan_n struct{ n int }

func (e flow_as_chain__chan_n) Error() string {rt.P("fixture.go:55:32 flow_as_chain__chan_n.Error")
	return "n"
}

type flow_as_chain__chan_w struct{ inner error }

func (w flow_as_chain__chan_w) Error() string {rt.P("fixture.go:61:32 flow_as_chain__chan_w.Error")
	return "w"
}

func (w flow_as_chain__chan_w) Unwrap() error {rt.P("fixture.go:65:32 flow_as_chain__chan_w.Unwrap")
	return w.inner
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:69:6 ctxChanE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__chan_n{n: x}
	w := flow_as_chain__chan_w{inner: inner}
	var target flow_as_chain__chan_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	ctxCh <- r
}

func flow_as_chain__chan() {rt.P("fixture.go:82:6 flow_as_chain__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flow_as_chain__wg_n struct{ n int }

func (e flow_as_chain__wg_n) Error() string {rt.P("fixture.go:92:30 flow_as_chain__wg_n.Error")
	return "n"
}

type flow_as_chain__wg_w struct{ inner error }

func (w flow_as_chain__wg_w) Error() string {rt.P("fixture.go:98:30 flow_as_chain__wg_w.Error")
	return "w"
}

func (w flow_as_chain__wg_w) Unwrap() error {rt.P("fixture.go:102:30 flow_as_chain__wg_w.Unwrap")
	return w.inner
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:106:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__wg_n{n: x}
	w := flow_as_chain__wg_w{inner: inner}
	var target flow_as_chain__wg_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	*ctxOut = r
	ctxGroup.Done()
}

func flow_as_chain__wg() {rt.P("fixture.go:120:6 flow_as_chain__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

type ctrl_1__go_n struct{ n int }

func (e ctrl_1__go_n) Error() string {rt.P("fixture.go:133:23 ctrl_1__go_n.Error")
	return "n"
}

type ctrl_1__go_w struct{ inner error }

func (w ctrl_1__go_w) Error() string {rt.P("fixture.go:139:23 ctrl_1__go_w.Error")
	return "w"
}

func (w ctrl_1__go_w) Unwrap() error {rt.P("fixture.go:143:23 ctrl_1__go_w.Unwrap")
	return w.inner
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:147:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__go_n{n: x}
	w := ctrl_1__go_w{inner: inner}
	var target ctrl_1__go_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:160:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type ctrl_1__chan_n struct{ n int }

func (e ctrl_1__chan_n) Error() string {rt.P("fixture.go:170:25 ctrl_1__chan_n.Error")
	return "n"
}

type ctrl_1__chan_w struct{ inner error }

func (w ctrl_1__chan_w) Error() string {rt.P("fixture.go:176:25 ctrl_1__chan_w.Error")
	return "w"
}

func (w ctrl_1__chan_w) Unwrap() error {rt.P("fixture.go:180:25 ctrl_1__chan_w.Unwrap")
	return w.inner
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:184:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__chan_n{n: x}
	w := ctrl_1__chan_w{inner: inner}
	var target ctrl_1__chan_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:197:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type ctrl_1__wg_n struct{ n int }

func (e ctrl_1__wg_n) Error() string {rt.P("fixture.go:207:23 ctrl_1__wg_n.Error")
	return "n"
}

type ctrl_1__wg_w struct{ inner error }

func (w ctrl_1__wg_w) Error() string {rt.P("fixture.go:213:23 ctrl_1__wg_w.Error")
	return "w"
}

func (w ctrl_1__wg_w) Unwrap() error {rt.P("fixture.go:217:23 ctrl_1__wg_w.Unwrap")
	return w.inner
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:221:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__wg_n{n: x}
	w := ctrl_1__wg_w{inner: inner}
	var target ctrl_1__wg_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:235:6 ctrl_1__wg")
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
	"flow_as_chain__go": flow_as_chain__go,
	"flow_as_chain__chan": flow_as_chain__chan,
	"flow_as_chain__wg": flow_as_chain__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
