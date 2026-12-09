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

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:32:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__go_n{n: x}
	w := flow_as_chain__go_w{inner: inner}
	var target flow_as_chain__go_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
	close(ctxDone)
}

func flow_as_chain__go() {rt.P("fixture.go:46:6 flow_as_chain__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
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

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:69:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__chan_n{n: x}
	w := flow_as_chain__chan_w{inner: inner}
	var target flow_as_chain__chan_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
	close(ctxDone)
}

func flow_as_chain__chan() {rt.P("fixture.go:84:6 flow_as_chain__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_as_chain__wg_n struct{ n int }

func (e flow_as_chain__wg_n) Error() string {rt.P("fixture.go:95:30 flow_as_chain__wg_n.Error")
	return "n"
}

type flow_as_chain__wg_w struct{ inner error }

func (w flow_as_chain__wg_w) Error() string {rt.P("fixture.go:101:30 flow_as_chain__wg_w.Error")
	return "w"
}

func (w flow_as_chain__wg_w) Unwrap() error {rt.P("fixture.go:105:30 flow_as_chain__wg_w.Unwrap")
	return w.inner
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:109:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__wg_n{n: x}
	w := flow_as_chain__wg_w{inner: inner}
	var target flow_as_chain__wg_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
	ctxGroup.Done()
}

func flow_as_chain__wg() {rt.P("fixture.go:123:6 flow_as_chain__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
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

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:147:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__go_n{n: x}
	w := ctrl_1__go_w{inner: inner}
	var target ctrl_1__go_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:161:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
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

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:184:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__chan_n{n: x}
	w := ctrl_1__chan_w{inner: inner}
	var target ctrl_1__chan_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:199:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_1__wg_n struct{ n int }

func (e ctrl_1__wg_n) Error() string {rt.P("fixture.go:210:23 ctrl_1__wg_n.Error")
	return "n"
}

type ctrl_1__wg_w struct{ inner error }

func (w ctrl_1__wg_w) Error() string {rt.P("fixture.go:216:23 ctrl_1__wg_w.Error")
	return "w"
}

func (w ctrl_1__wg_w) Unwrap() error {rt.P("fixture.go:220:23 ctrl_1__wg_w.Unwrap")
	return w.inner
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:224:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__wg_n{n: x}
	w := ctrl_1__wg_w{inner: inner}
	var target ctrl_1__wg_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:238:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flow_as_chain_string__go_n struct{ n string }

func (e flow_as_chain_string__go_n) Error() string {rt.P("fixture.go:248:37 flow_as_chain_string__go_n.Error")
	return "n"
}

type flow_as_chain_string__go_w struct{ inner error }

func (w flow_as_chain_string__go_w) Error() string {rt.P("fixture.go:254:37 flow_as_chain_string__go_w.Error")
	return "w"
}

func (w flow_as_chain_string__go_w) Unwrap() error {rt.P("fixture.go:258:37 flow_as_chain_string__go_w.Unwrap")
	return w.inner
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:262:6 ctxGoSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string__go_n{n: x}
	w := flow_as_chain_string__go_w{inner: inner}
	var target flow_as_chain_string__go_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
	close(ctxDone)
}

func flow_as_chain_string__go() {rt.P("fixture.go:276:6 flow_as_chain_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flow_as_chain_string__chan_n struct{ n string }

func (e flow_as_chain_string__chan_n) Error() string {rt.P("fixture.go:285:39 flow_as_chain_string__chan_n.Error")
	return "n"
}

type flow_as_chain_string__chan_w struct{ inner error }

func (w flow_as_chain_string__chan_w) Error() string {rt.P("fixture.go:291:39 flow_as_chain_string__chan_w.Error")
	return "w"
}

func (w flow_as_chain_string__chan_w) Unwrap() error {rt.P("fixture.go:295:39 flow_as_chain_string__chan_w.Unwrap")
	return w.inner
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:299:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string__chan_n{n: x}
	w := flow_as_chain_string__chan_w{inner: inner}
	var target flow_as_chain_string__chan_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
	close(ctxDone)
}

func flow_as_chain_string__chan() {rt.P("fixture.go:314:6 flow_as_chain_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_as_chain_string__wg_n struct{ n string }

func (e flow_as_chain_string__wg_n) Error() string {rt.P("fixture.go:325:37 flow_as_chain_string__wg_n.Error")
	return "n"
}

type flow_as_chain_string__wg_w struct{ inner error }

func (w flow_as_chain_string__wg_w) Error() string {rt.P("fixture.go:331:37 flow_as_chain_string__wg_w.Error")
	return "w"
}

func (w flow_as_chain_string__wg_w) Unwrap() error {rt.P("fixture.go:335:37 flow_as_chain_string__wg_w.Unwrap")
	return w.inner
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:339:6 ctxWgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string__wg_n{n: x}
	w := flow_as_chain_string__wg_w{inner: inner}
	var target flow_as_chain_string__wg_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
	ctxGroup.Done()
}

func flow_as_chain_string__wg() {rt.P("fixture.go:353:6 flow_as_chain_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_2__go_n struct{ n string }

func (e ctrl_2__go_n) Error() string {rt.P("fixture.go:363:23 ctrl_2__go_n.Error")
	return "n"
}

type ctrl_2__go_w struct{ inner error }

func (w ctrl_2__go_w) Error() string {rt.P("fixture.go:369:23 ctrl_2__go_w.Error")
	return "w"
}

func (w ctrl_2__go_w) Unwrap() error {rt.P("fixture.go:373:23 ctrl_2__go_w.Unwrap")
	return w.inner
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:377:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__go_n{n: x}
	w := ctrl_2__go_w{inner: inner}
	var target ctrl_2__go_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:391:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_2__chan_n struct{ n string }

func (e ctrl_2__chan_n) Error() string {rt.P("fixture.go:400:25 ctrl_2__chan_n.Error")
	return "n"
}

type ctrl_2__chan_w struct{ inner error }

func (w ctrl_2__chan_w) Error() string {rt.P("fixture.go:406:25 ctrl_2__chan_w.Error")
	return "w"
}

func (w ctrl_2__chan_w) Unwrap() error {rt.P("fixture.go:410:25 ctrl_2__chan_w.Unwrap")
	return w.inner
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:414:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__chan_n{n: x}
	w := ctrl_2__chan_w{inner: inner}
	var target ctrl_2__chan_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:429:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_2__wg_n struct{ n string }

func (e ctrl_2__wg_n) Error() string {rt.P("fixture.go:440:23 ctrl_2__wg_n.Error")
	return "n"
}

type ctrl_2__wg_w struct{ inner error }

func (w ctrl_2__wg_w) Error() string {rt.P("fixture.go:446:23 ctrl_2__wg_w.Error")
	return "w"
}

func (w ctrl_2__wg_w) Unwrap() error {rt.P("fixture.go:450:23 ctrl_2__wg_w.Unwrap")
	return w.inner
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:454:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__wg_n{n: x}
	w := ctrl_2__wg_w{inner: inner}
	var target ctrl_2__wg_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:468:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_as_chain__go": flow_as_chain__go,
	"flow_as_chain__chan": flow_as_chain__chan,
	"flow_as_chain__wg": flow_as_chain__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_as_chain_string__go": flow_as_chain_string__go,
	"flow_as_chain_string__chan": flow_as_chain_string__chan,
	"flow_as_chain_string__wg": flow_as_chain_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
