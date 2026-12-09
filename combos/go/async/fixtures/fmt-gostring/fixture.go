package main

import (
	"fmt"
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_fmt_gostring_method__go_gs struct{ n int }

func (t flow_fmt_gostring_method__go_gs) GoString() string {rt.P("fixture.go:18:42 flow_fmt_gostring_method__go_gs.GoString")
	txt := flow_fmt_gostring_method__go_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__go_text(v int) string {rt.P("fixture.go:23:6 flow_fmt_gostring_method__go_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__go_view(s string) int {rt.P("fixture.go:27:6 flow_fmt_gostring_method__go_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:36:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__go_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__go_view(s)
	sink(r)
	close(ctxDone)
}

func flow_fmt_gostring_method__go() {rt.P("fixture.go:47:6 flow_fmt_gostring_method__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flow_fmt_gostring_method__chan_gs struct{ n int }

func (t flow_fmt_gostring_method__chan_gs) GoString() string {rt.P("fixture.go:56:44 flow_fmt_gostring_method__chan_gs.GoString")
	txt := flow_fmt_gostring_method__chan_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__chan_text(v int) string {rt.P("fixture.go:61:6 flow_fmt_gostring_method__chan_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__chan_view(s string) int {rt.P("fixture.go:65:6 flow_fmt_gostring_method__chan_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:74:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__chan_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__chan_view(s)
	sink(r)
	close(ctxDone)
}

func flow_fmt_gostring_method__chan() {rt.P("fixture.go:86:6 flow_fmt_gostring_method__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_fmt_gostring_method__wg_gs struct{ n int }

func (t flow_fmt_gostring_method__wg_gs) GoString() string {rt.P("fixture.go:97:42 flow_fmt_gostring_method__wg_gs.GoString")
	txt := flow_fmt_gostring_method__wg_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__wg_text(v int) string {rt.P("fixture.go:102:6 flow_fmt_gostring_method__wg_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__wg_view(s string) int {rt.P("fixture.go:106:6 flow_fmt_gostring_method__wg_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:115:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__wg_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__wg_view(s)
	sink(r)
	ctxGroup.Done()
}

func flow_fmt_gostring_method__wg() {rt.P("fixture.go:126:6 flow_fmt_gostring_method__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_1__go_gs struct{ n int }

func (t ctrl_1__go_gs) GoString() string {rt.P("fixture.go:136:24 ctrl_1__go_gs.GoString")
	txt := ctrl_1__go_text(t.n)
	return "g" + txt
}

func ctrl_1__go_text(v int) string {rt.P("fixture.go:141:6 ctrl_1__go_text")
	return fmt.Sprint(v)
}

func ctrl_1__go_view(s string) int {rt.P("fixture.go:145:6 ctrl_1__go_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:154:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__go_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__go_view(s)
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:165:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_1__chan_gs struct{ n int }

func (t ctrl_1__chan_gs) GoString() string {rt.P("fixture.go:174:26 ctrl_1__chan_gs.GoString")
	txt := ctrl_1__chan_text(t.n)
	return "g" + txt
}

func ctrl_1__chan_text(v int) string {rt.P("fixture.go:179:6 ctrl_1__chan_text")
	return fmt.Sprint(v)
}

func ctrl_1__chan_view(s string) int {rt.P("fixture.go:183:6 ctrl_1__chan_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:192:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__chan_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__chan_view(s)
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:204:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_1__wg_gs struct{ n int }

func (t ctrl_1__wg_gs) GoString() string {rt.P("fixture.go:215:24 ctrl_1__wg_gs.GoString")
	txt := ctrl_1__wg_text(t.n)
	return "g" + txt
}

func ctrl_1__wg_text(v int) string {rt.P("fixture.go:220:6 ctrl_1__wg_text")
	return fmt.Sprint(v)
}

func ctrl_1__wg_view(s string) int {rt.P("fixture.go:224:6 ctrl_1__wg_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:233:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__wg_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__wg_view(s)
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:244:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flow_fmt_gostring_method_string__go_gs struct{ n string }

func (t flow_fmt_gostring_method_string__go_gs) GoString() string {rt.P("fixture.go:254:49 flow_fmt_gostring_method_string__go_gs.GoString")
	txt := flow_fmt_gostring_method_string__go_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string__go_text(v string) string {rt.P("fixture.go:259:6 flow_fmt_gostring_method_string__go_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string__go_view(s string) string {rt.P("fixture.go:263:6 flow_fmt_gostring_method_string__go_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:272:6 ctxGoSE")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_gostring_method_string__go_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_string__go_view(s)
	sinkString(r)
	close(ctxDone)
}

func flow_fmt_gostring_method_string__go() {rt.P("fixture.go:283:6 flow_fmt_gostring_method_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flow_fmt_gostring_method_string__chan_gs struct{ n string }

func (t flow_fmt_gostring_method_string__chan_gs) GoString() string {rt.P("fixture.go:292:51 flow_fmt_gostring_method_string__chan_gs.GoString")
	txt := flow_fmt_gostring_method_string__chan_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string__chan_text(v string) string {rt.P("fixture.go:297:6 flow_fmt_gostring_method_string__chan_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string__chan_view(s string) string {rt.P("fixture.go:301:6 flow_fmt_gostring_method_string__chan_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:310:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_gostring_method_string__chan_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_string__chan_view(s)
	sinkString(r)
	close(ctxDone)
}

func flow_fmt_gostring_method_string__chan() {rt.P("fixture.go:322:6 flow_fmt_gostring_method_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_fmt_gostring_method_string__wg_gs struct{ n string }

func (t flow_fmt_gostring_method_string__wg_gs) GoString() string {rt.P("fixture.go:333:49 flow_fmt_gostring_method_string__wg_gs.GoString")
	txt := flow_fmt_gostring_method_string__wg_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string__wg_text(v string) string {rt.P("fixture.go:338:6 flow_fmt_gostring_method_string__wg_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string__wg_view(s string) string {rt.P("fixture.go:342:6 flow_fmt_gostring_method_string__wg_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:351:6 ctxWgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_gostring_method_string__wg_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_string__wg_view(s)
	sinkString(r)
	ctxGroup.Done()
}

func flow_fmt_gostring_method_string__wg() {rt.P("fixture.go:362:6 flow_fmt_gostring_method_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_2__go_gs struct{ n string }

func (t ctrl_2__go_gs) GoString() string {rt.P("fixture.go:372:24 ctrl_2__go_gs.GoString")
	txt := ctrl_2__go_text(t.n)
	return "g" + txt
}

func ctrl_2__go_text(v string) string {rt.P("fixture.go:377:6 ctrl_2__go_text")
	return fmt.Sprint(v)
}

func ctrl_2__go_view(s string) string {rt.P("fixture.go:381:6 ctrl_2__go_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:390:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__go_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_2__go_view(s)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:401:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_2__chan_gs struct{ n string }

func (t ctrl_2__chan_gs) GoString() string {rt.P("fixture.go:410:26 ctrl_2__chan_gs.GoString")
	txt := ctrl_2__chan_text(t.n)
	return "g" + txt
}

func ctrl_2__chan_text(v string) string {rt.P("fixture.go:415:6 ctrl_2__chan_text")
	return fmt.Sprint(v)
}

func ctrl_2__chan_view(s string) string {rt.P("fixture.go:419:6 ctrl_2__chan_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:428:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__chan_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_2__chan_view(s)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:440:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_2__wg_gs struct{ n string }

func (t ctrl_2__wg_gs) GoString() string {rt.P("fixture.go:451:24 ctrl_2__wg_gs.GoString")
	txt := ctrl_2__wg_text(t.n)
	return "g" + txt
}

func ctrl_2__wg_text(v string) string {rt.P("fixture.go:456:6 ctrl_2__wg_text")
	return fmt.Sprint(v)
}

func ctrl_2__wg_view(s string) string {rt.P("fixture.go:460:6 ctrl_2__wg_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:469:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__wg_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_2__wg_view(s)
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:480:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_fmt_gostring_method__go": flow_fmt_gostring_method__go,
	"flow_fmt_gostring_method__chan": flow_fmt_gostring_method__chan,
	"flow_fmt_gostring_method__wg": flow_fmt_gostring_method__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_fmt_gostring_method_string__go": flow_fmt_gostring_method_string__go,
	"flow_fmt_gostring_method_string__chan": flow_fmt_gostring_method_string__chan,
	"flow_fmt_gostring_method_string__wg": flow_fmt_gostring_method_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
