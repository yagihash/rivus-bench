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

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:32:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__go_n{n: x}
	w := flow_unwrap_method__go_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__go_n).n
	sink(r)
	close(ctxDone)
}

func flow_unwrap_method__go() {rt.P("fixture.go:44:6 flow_unwrap_method__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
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

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:67:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__chan_n{n: x}
	w := flow_unwrap_method__chan_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__chan_n).n
	sink(r)
	close(ctxDone)
}

func flow_unwrap_method__chan() {rt.P("fixture.go:80:6 flow_unwrap_method__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_unwrap_method__wg_n struct{ n int }

func (e flow_unwrap_method__wg_n) Error() string {rt.P("fixture.go:91:35 flow_unwrap_method__wg_n.Error")
	return "n"
}

type flow_unwrap_method__wg_w struct{ inner error }

func (w flow_unwrap_method__wg_w) Error() string {rt.P("fixture.go:97:35 flow_unwrap_method__wg_w.Error")
	return "w"
}

func (w flow_unwrap_method__wg_w) Unwrap() error {rt.P("fixture.go:101:35 flow_unwrap_method__wg_w.Unwrap")
	return w.inner
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:105:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__wg_n{n: x}
	w := flow_unwrap_method__wg_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__wg_n).n
	sink(r)
	ctxGroup.Done()
}

func flow_unwrap_method__wg() {rt.P("fixture.go:117:6 flow_unwrap_method__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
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

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:141:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__go_n{n: x}
	w := ctrl_1__go_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__go_n).n
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:153:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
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

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:176:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__chan_n{n: x}
	w := ctrl_1__chan_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__chan_n).n
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:189:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_1__wg_n struct{ n int }

func (e ctrl_1__wg_n) Error() string {rt.P("fixture.go:200:23 ctrl_1__wg_n.Error")
	return "n"
}

type ctrl_1__wg_w struct{ inner error }

func (w ctrl_1__wg_w) Error() string {rt.P("fixture.go:206:23 ctrl_1__wg_w.Error")
	return "w"
}

func (w ctrl_1__wg_w) Unwrap() error {rt.P("fixture.go:210:23 ctrl_1__wg_w.Unwrap")
	return w.inner
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:214:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__wg_n{n: x}
	w := ctrl_1__wg_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__wg_n).n
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:226:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flow_unwrap_method_string__go_n struct{ n string }

func (e flow_unwrap_method_string__go_n) Error() string {rt.P("fixture.go:236:42 flow_unwrap_method_string__go_n.Error")
	return "n"
}

type flow_unwrap_method_string__go_w struct{ inner error }

func (w flow_unwrap_method_string__go_w) Error() string {rt.P("fixture.go:242:42 flow_unwrap_method_string__go_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__go_w) Unwrap() error {rt.P("fixture.go:246:42 flow_unwrap_method_string__go_w.Unwrap")
	return w.inner
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:250:6 ctxGoSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string__go_n{n: x}
	w := flow_unwrap_method_string__go_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string__go_n).n
	sinkString(r)
	close(ctxDone)
}

func flow_unwrap_method_string__go() {rt.P("fixture.go:262:6 flow_unwrap_method_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flow_unwrap_method_string__chan_n struct{ n string }

func (e flow_unwrap_method_string__chan_n) Error() string {rt.P("fixture.go:271:44 flow_unwrap_method_string__chan_n.Error")
	return "n"
}

type flow_unwrap_method_string__chan_w struct{ inner error }

func (w flow_unwrap_method_string__chan_w) Error() string {rt.P("fixture.go:277:44 flow_unwrap_method_string__chan_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__chan_w) Unwrap() error {rt.P("fixture.go:281:44 flow_unwrap_method_string__chan_w.Unwrap")
	return w.inner
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:285:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string__chan_n{n: x}
	w := flow_unwrap_method_string__chan_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string__chan_n).n
	sinkString(r)
	close(ctxDone)
}

func flow_unwrap_method_string__chan() {rt.P("fixture.go:298:6 flow_unwrap_method_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_unwrap_method_string__wg_n struct{ n string }

func (e flow_unwrap_method_string__wg_n) Error() string {rt.P("fixture.go:309:42 flow_unwrap_method_string__wg_n.Error")
	return "n"
}

type flow_unwrap_method_string__wg_w struct{ inner error }

func (w flow_unwrap_method_string__wg_w) Error() string {rt.P("fixture.go:315:42 flow_unwrap_method_string__wg_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__wg_w) Unwrap() error {rt.P("fixture.go:319:42 flow_unwrap_method_string__wg_w.Unwrap")
	return w.inner
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:323:6 ctxWgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string__wg_n{n: x}
	w := flow_unwrap_method_string__wg_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string__wg_n).n
	sinkString(r)
	ctxGroup.Done()
}

func flow_unwrap_method_string__wg() {rt.P("fixture.go:335:6 flow_unwrap_method_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_2__go_n struct{ n string }

func (e ctrl_2__go_n) Error() string {rt.P("fixture.go:345:23 ctrl_2__go_n.Error")
	return "n"
}

type ctrl_2__go_w struct{ inner error }

func (w ctrl_2__go_w) Error() string {rt.P("fixture.go:351:23 ctrl_2__go_w.Error")
	return "w"
}

func (w ctrl_2__go_w) Unwrap() error {rt.P("fixture.go:355:23 ctrl_2__go_w.Unwrap")
	return w.inner
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:359:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__go_n{n: x}
	w := ctrl_2__go_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_2__go_n).n
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:371:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_2__chan_n struct{ n string }

func (e ctrl_2__chan_n) Error() string {rt.P("fixture.go:380:25 ctrl_2__chan_n.Error")
	return "n"
}

type ctrl_2__chan_w struct{ inner error }

func (w ctrl_2__chan_w) Error() string {rt.P("fixture.go:386:25 ctrl_2__chan_w.Error")
	return "w"
}

func (w ctrl_2__chan_w) Unwrap() error {rt.P("fixture.go:390:25 ctrl_2__chan_w.Unwrap")
	return w.inner
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:394:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__chan_n{n: x}
	w := ctrl_2__chan_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_2__chan_n).n
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:407:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_2__wg_n struct{ n string }

func (e ctrl_2__wg_n) Error() string {rt.P("fixture.go:418:23 ctrl_2__wg_n.Error")
	return "n"
}

type ctrl_2__wg_w struct{ inner error }

func (w ctrl_2__wg_w) Error() string {rt.P("fixture.go:424:23 ctrl_2__wg_w.Error")
	return "w"
}

func (w ctrl_2__wg_w) Unwrap() error {rt.P("fixture.go:428:23 ctrl_2__wg_w.Unwrap")
	return w.inner
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:432:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__wg_n{n: x}
	w := ctrl_2__wg_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_2__wg_n).n
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:444:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_unwrap_method__go": flow_unwrap_method__go,
	"flow_unwrap_method__chan": flow_unwrap_method__chan,
	"flow_unwrap_method__wg": flow_unwrap_method__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_unwrap_method_string__go": flow_unwrap_method_string__go,
	"flow_unwrap_method_string__chan": flow_unwrap_method_string__chan,
	"flow_unwrap_method_string__wg": flow_unwrap_method_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
