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

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:36:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__go_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__go_view(s)
	ctxRes <- r
}

func flow_fmt_gostring_method__go() {rt.P("fixture.go:46:6 flow_fmt_gostring_method__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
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

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:74:6 ctxChanE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__chan_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__chan_view(s)
	ctxCh <- r
}

func flow_fmt_gostring_method__chan() {rt.P("fixture.go:84:6 flow_fmt_gostring_method__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flow_fmt_gostring_method__wg_gs struct{ n int }

func (t flow_fmt_gostring_method__wg_gs) GoString() string {rt.P("fixture.go:94:42 flow_fmt_gostring_method__wg_gs.GoString")
	txt := flow_fmt_gostring_method__wg_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__wg_text(v int) string {rt.P("fixture.go:99:6 flow_fmt_gostring_method__wg_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__wg_view(s string) int {rt.P("fixture.go:103:6 flow_fmt_gostring_method__wg_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:112:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__wg_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__wg_view(s)
	*ctxOut = r
	ctxGroup.Done()
}

func flow_fmt_gostring_method__wg() {rt.P("fixture.go:123:6 flow_fmt_gostring_method__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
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

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:154:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__go_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__go_view(s)
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:164:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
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

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:192:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__chan_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__chan_view(s)
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:202:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type ctrl_1__wg_gs struct{ n int }

func (t ctrl_1__wg_gs) GoString() string {rt.P("fixture.go:212:24 ctrl_1__wg_gs.GoString")
	txt := ctrl_1__wg_text(t.n)
	return "g" + txt
}

func ctrl_1__wg_text(v int) string {rt.P("fixture.go:217:6 ctrl_1__wg_text")
	return fmt.Sprint(v)
}

func ctrl_1__wg_view(s string) int {rt.P("fixture.go:221:6 ctrl_1__wg_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:230:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__wg_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__wg_view(s)
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:241:6 ctrl_1__wg")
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
	"flow_fmt_gostring_method__go": flow_fmt_gostring_method__go,
	"flow_fmt_gostring_method__chan": flow_fmt_gostring_method__chan,
	"flow_fmt_gostring_method__wg": flow_fmt_gostring_method__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
