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

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:37:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__go_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__go_view(s)
	ctxRes <- r
}

func flow_fmt_format_method__go() {rt.P("fixture.go:47:6 flow_fmt_format_method__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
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

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:76:6 ctxChanE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__chan_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__chan_view(s)
	ctxCh <- r
}

func flow_fmt_format_method__chan() {rt.P("fixture.go:86:6 flow_fmt_format_method__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flow_fmt_format_method__wg_f struct{ n int }

func (t flow_fmt_format_method__wg_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:96:39 flow_fmt_format_method__wg_f.Format")
	txt := flow_fmt_format_method__wg_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__wg_text(v int) string {rt.P("fixture.go:102:6 flow_fmt_format_method__wg_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__wg_view(s string) int {rt.P("fixture.go:106:6 flow_fmt_format_method__wg_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:115:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__wg_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__wg_view(s)
	*ctxOut = r
	ctxGroup.Done()
}

func flow_fmt_format_method__wg() {rt.P("fixture.go:126:6 flow_fmt_format_method__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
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

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:158:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__go_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__go_view(s)
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:168:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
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

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:197:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__chan_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__chan_view(s)
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:207:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type ctrl_1__wg_f struct{ n int }

func (t ctrl_1__wg_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:217:23 ctrl_1__wg_f.Format")
	txt := ctrl_1__wg_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__wg_text(v int) string {rt.P("fixture.go:223:6 ctrl_1__wg_text")
	return fmt.Sprint(v)
}

func ctrl_1__wg_view(s string) int {rt.P("fixture.go:227:6 ctrl_1__wg_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:236:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__wg_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__wg_view(s)
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:247:6 ctrl_1__wg")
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
	"flow_fmt_format_method__go": flow_fmt_format_method__go,
	"flow_fmt_format_method__chan": flow_fmt_format_method__chan,
	"flow_fmt_format_method__wg": flow_fmt_format_method__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
