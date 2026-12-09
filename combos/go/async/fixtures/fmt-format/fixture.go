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

type flow_fmt_format_method__go_f struct{ n int }

func (t flow_fmt_format_method__go_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:18:39 flow_fmt_format_method__go_f.Format")
	txt := flow_fmt_format_method__go_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__go_text(v int) string {rt.P("fixture.go:24:6 flow_fmt_format_method__go_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__go_view(s string) int {rt.P("fixture.go:28:6 flow_fmt_format_method__go_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:37:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__go_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__go_view(s)
	sink(r)
	close(ctxDone)
}

func flow_fmt_format_method__go() {rt.P("fixture.go:48:6 flow_fmt_format_method__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flow_fmt_format_method__chan_f struct{ n int }

func (t flow_fmt_format_method__chan_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:57:41 flow_fmt_format_method__chan_f.Format")
	txt := flow_fmt_format_method__chan_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__chan_text(v int) string {rt.P("fixture.go:63:6 flow_fmt_format_method__chan_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__chan_view(s string) int {rt.P("fixture.go:67:6 flow_fmt_format_method__chan_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:76:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__chan_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__chan_view(s)
	sink(r)
	close(ctxDone)
}

func flow_fmt_format_method__chan() {rt.P("fixture.go:88:6 flow_fmt_format_method__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_fmt_format_method__wg_f struct{ n int }

func (t flow_fmt_format_method__wg_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:99:39 flow_fmt_format_method__wg_f.Format")
	txt := flow_fmt_format_method__wg_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__wg_text(v int) string {rt.P("fixture.go:105:6 flow_fmt_format_method__wg_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__wg_view(s string) int {rt.P("fixture.go:109:6 flow_fmt_format_method__wg_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:118:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__wg_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__wg_view(s)
	sink(r)
	ctxGroup.Done()
}

func flow_fmt_format_method__wg() {rt.P("fixture.go:129:6 flow_fmt_format_method__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_1__go_f struct{ n int }

func (t ctrl_1__go_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:139:23 ctrl_1__go_f.Format")
	txt := ctrl_1__go_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__go_text(v int) string {rt.P("fixture.go:145:6 ctrl_1__go_text")
	return fmt.Sprint(v)
}

func ctrl_1__go_view(s string) int {rt.P("fixture.go:149:6 ctrl_1__go_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:158:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__go_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__go_view(s)
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:169:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_1__chan_f struct{ n int }

func (t ctrl_1__chan_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:178:25 ctrl_1__chan_f.Format")
	txt := ctrl_1__chan_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__chan_text(v int) string {rt.P("fixture.go:184:6 ctrl_1__chan_text")
	return fmt.Sprint(v)
}

func ctrl_1__chan_view(s string) int {rt.P("fixture.go:188:6 ctrl_1__chan_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:197:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__chan_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__chan_view(s)
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:209:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_1__wg_f struct{ n int }

func (t ctrl_1__wg_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:220:23 ctrl_1__wg_f.Format")
	txt := ctrl_1__wg_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__wg_text(v int) string {rt.P("fixture.go:226:6 ctrl_1__wg_text")
	return fmt.Sprint(v)
}

func ctrl_1__wg_view(s string) int {rt.P("fixture.go:230:6 ctrl_1__wg_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:239:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__wg_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__wg_view(s)
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:250:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flow_fmt_format_method_string__go_f struct{ n string }

func (t flow_fmt_format_method_string__go_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:260:46 flow_fmt_format_method_string__go_f.Format")
	txt := flow_fmt_format_method_string__go_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method_string__go_text(v string) string {rt.P("fixture.go:266:6 flow_fmt_format_method_string__go_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method_string__go_view(s string) string {rt.P("fixture.go:270:6 flow_fmt_format_method_string__go_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:279:6 ctxGoSE")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_format_method_string__go_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method_string__go_view(s)
	sinkString(r)
	close(ctxDone)
}

func flow_fmt_format_method_string__go() {rt.P("fixture.go:290:6 flow_fmt_format_method_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flow_fmt_format_method_string__chan_f struct{ n string }

func (t flow_fmt_format_method_string__chan_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:299:48 flow_fmt_format_method_string__chan_f.Format")
	txt := flow_fmt_format_method_string__chan_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method_string__chan_text(v string) string {rt.P("fixture.go:305:6 flow_fmt_format_method_string__chan_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method_string__chan_view(s string) string {rt.P("fixture.go:309:6 flow_fmt_format_method_string__chan_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:318:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_format_method_string__chan_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method_string__chan_view(s)
	sinkString(r)
	close(ctxDone)
}

func flow_fmt_format_method_string__chan() {rt.P("fixture.go:330:6 flow_fmt_format_method_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_fmt_format_method_string__wg_f struct{ n string }

func (t flow_fmt_format_method_string__wg_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:341:46 flow_fmt_format_method_string__wg_f.Format")
	txt := flow_fmt_format_method_string__wg_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method_string__wg_text(v string) string {rt.P("fixture.go:347:6 flow_fmt_format_method_string__wg_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method_string__wg_view(s string) string {rt.P("fixture.go:351:6 flow_fmt_format_method_string__wg_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:360:6 ctxWgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_format_method_string__wg_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method_string__wg_view(s)
	sinkString(r)
	ctxGroup.Done()
}

func flow_fmt_format_method_string__wg() {rt.P("fixture.go:371:6 flow_fmt_format_method_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_2__go_f struct{ n string }

func (t ctrl_2__go_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:381:23 ctrl_2__go_f.Format")
	txt := ctrl_2__go_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_2__go_text(v string) string {rt.P("fixture.go:387:6 ctrl_2__go_text")
	return fmt.Sprint(v)
}

func ctrl_2__go_view(s string) string {rt.P("fixture.go:391:6 ctrl_2__go_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:400:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__go_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_2__go_view(s)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:411:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_2__chan_f struct{ n string }

func (t ctrl_2__chan_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:420:25 ctrl_2__chan_f.Format")
	txt := ctrl_2__chan_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_2__chan_text(v string) string {rt.P("fixture.go:426:6 ctrl_2__chan_text")
	return fmt.Sprint(v)
}

func ctrl_2__chan_view(s string) string {rt.P("fixture.go:430:6 ctrl_2__chan_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:439:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__chan_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_2__chan_view(s)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:451:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_2__wg_f struct{ n string }

func (t ctrl_2__wg_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:462:23 ctrl_2__wg_f.Format")
	txt := ctrl_2__wg_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_2__wg_text(v string) string {rt.P("fixture.go:468:6 ctrl_2__wg_text")
	return fmt.Sprint(v)
}

func ctrl_2__wg_view(s string) string {rt.P("fixture.go:472:6 ctrl_2__wg_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:481:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__wg_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_2__wg_view(s)
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:492:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_fmt_format_method__go": flow_fmt_format_method__go,
	"flow_fmt_format_method__chan": flow_fmt_format_method__chan,
	"flow_fmt_format_method__wg": flow_fmt_format_method__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_fmt_format_method_string__go": flow_fmt_format_method_string__go,
	"flow_fmt_format_method_string__chan": flow_fmt_format_method_string__chan,
	"flow_fmt_format_method_string__wg": flow_fmt_format_method_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
