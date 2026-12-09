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

type flow_unwrap_method__go_n struct{ n int }

func (e flow_unwrap_method__go_n) Error() string {rt.P("fixture.go:18:35 flow_unwrap_method__go_n.Error")
	return "n"
}

type flow_unwrap_method__go_w struct{ inner error }

func (w flow_unwrap_method__go_w) Error() string {rt.P("fixture.go:24:35 flow_unwrap_method__go_w.Error")
	return "w"
}

func (w flow_unwrap_method__go_w) Unwrap() error {rt.P("fixture.go:28:35 flow_unwrap_method__go_w.Unwrap")
	return w.inner
}

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:32:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__go_n{n: x}
	w := flow_unwrap_method__go_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__go_n).n
	ctxRes <- r
}

func flow_unwrap_method__go() {rt.P("fixture.go:43:6 flow_unwrap_method__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type flow_unwrap_method__chan_n struct{ n int }

func (e flow_unwrap_method__chan_n) Error() string {rt.P("fixture.go:53:37 flow_unwrap_method__chan_n.Error")
	return "n"
}

type flow_unwrap_method__chan_w struct{ inner error }

func (w flow_unwrap_method__chan_w) Error() string {rt.P("fixture.go:59:37 flow_unwrap_method__chan_w.Error")
	return "w"
}

func (w flow_unwrap_method__chan_w) Unwrap() error {rt.P("fixture.go:63:37 flow_unwrap_method__chan_w.Unwrap")
	return w.inner
}

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:67:6 ctxChanE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__chan_n{n: x}
	w := flow_unwrap_method__chan_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__chan_n).n
	ctxCh <- r
}

func flow_unwrap_method__chan() {rt.P("fixture.go:78:6 flow_unwrap_method__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flow_unwrap_method__wg_n struct{ n int }

func (e flow_unwrap_method__wg_n) Error() string {rt.P("fixture.go:88:35 flow_unwrap_method__wg_n.Error")
	return "n"
}

type flow_unwrap_method__wg_w struct{ inner error }

func (w flow_unwrap_method__wg_w) Error() string {rt.P("fixture.go:94:35 flow_unwrap_method__wg_w.Error")
	return "w"
}

func (w flow_unwrap_method__wg_w) Unwrap() error {rt.P("fixture.go:98:35 flow_unwrap_method__wg_w.Unwrap")
	return w.inner
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:102:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__wg_n{n: x}
	w := flow_unwrap_method__wg_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__wg_n).n
	*ctxOut = r
	ctxGroup.Done()
}

func flow_unwrap_method__wg() {rt.P("fixture.go:114:6 flow_unwrap_method__wg")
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

func (e ctrl_1__go_n) Error() string {rt.P("fixture.go:127:23 ctrl_1__go_n.Error")
	return "n"
}

type ctrl_1__go_w struct{ inner error }

func (w ctrl_1__go_w) Error() string {rt.P("fixture.go:133:23 ctrl_1__go_w.Error")
	return "w"
}

func (w ctrl_1__go_w) Unwrap() error {rt.P("fixture.go:137:23 ctrl_1__go_w.Unwrap")
	return w.inner
}

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:141:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__go_n{n: x}
	w := ctrl_1__go_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__go_n).n
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:152:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
}

type ctrl_1__chan_n struct{ n int }

func (e ctrl_1__chan_n) Error() string {rt.P("fixture.go:162:25 ctrl_1__chan_n.Error")
	return "n"
}

type ctrl_1__chan_w struct{ inner error }

func (w ctrl_1__chan_w) Error() string {rt.P("fixture.go:168:25 ctrl_1__chan_w.Error")
	return "w"
}

func (w ctrl_1__chan_w) Unwrap() error {rt.P("fixture.go:172:25 ctrl_1__chan_w.Unwrap")
	return w.inner
}

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:176:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__chan_n{n: x}
	w := ctrl_1__chan_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__chan_n).n
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:187:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type ctrl_1__wg_n struct{ n int }

func (e ctrl_1__wg_n) Error() string {rt.P("fixture.go:197:23 ctrl_1__wg_n.Error")
	return "n"
}

type ctrl_1__wg_w struct{ inner error }

func (w ctrl_1__wg_w) Error() string {rt.P("fixture.go:203:23 ctrl_1__wg_w.Error")
	return "w"
}

func (w ctrl_1__wg_w) Unwrap() error {rt.P("fixture.go:207:23 ctrl_1__wg_w.Unwrap")
	return w.inner
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:211:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__wg_n{n: x}
	w := ctrl_1__wg_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__wg_n).n
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:223:6 ctrl_1__wg")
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
	"flow_unwrap_method__go": flow_unwrap_method__go,
	"flow_unwrap_method__chan": flow_unwrap_method__chan,
	"flow_unwrap_method__wg": flow_unwrap_method__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
