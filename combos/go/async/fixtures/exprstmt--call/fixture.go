package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_call_effect__go_work(p *int, v int) int {rt.P("fixture.go:15:6 flow_call_effect__go_work")
	*p = v
	return v
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:20:6 ctxGoE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__go_work(&x, a)
	sink(x)
	close(ctxDone)
}

func flow_call_effect__go() {rt.P("fixture.go:30:6 flow_call_effect__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flow_call_effect__chan_work(p *int, v int) int {rt.P("fixture.go:37:6 flow_call_effect__chan_work")
	*p = v
	return v
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:42:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__chan_work(&x, a)
	sink(x)
	close(ctxDone)
}

func flow_call_effect__chan() {rt.P("fixture.go:53:6 flow_call_effect__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_call_effect__wg_work(p *int, v int) int {rt.P("fixture.go:62:6 flow_call_effect__wg_work")
	*p = v
	return v
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:67:6 ctxWgE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__wg_work(&x, a)
	sink(x)
	ctxGroup.Done()
}

func flow_call_effect__wg() {rt.P("fixture.go:77:6 flow_call_effect__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_1__go_work(p *int, v int) int {rt.P("fixture.go:85:6 ctrl_1__go_work")
	*p = v
	return v
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:90:6 ctxGoC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__go_work(&x, a)
	sink(x)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:100:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_1__chan_work(p *int, v int) int {rt.P("fixture.go:107:6 ctrl_1__chan_work")
	*p = v
	return v
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:112:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__chan_work(&x, a)
	sink(x)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:123:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_1__wg_work(p *int, v int) int {rt.P("fixture.go:132:6 ctrl_1__wg_work")
	*p = v
	return v
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:137:6 ctxWgC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__wg_work(&x, a)
	sink(x)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:147:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flow_call_effect_string__go_work(p *string, v string) string {rt.P("fixture.go:155:6 flow_call_effect_string__go_work")
	*p = v
	return v
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:160:6 ctxGoSE")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_call_effect_string__go_work(&x, a)
	sinkString(x)
	close(ctxDone)
}

func flow_call_effect_string__go() {rt.P("fixture.go:170:6 flow_call_effect_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flow_call_effect_string__chan_work(p *string, v string) string {rt.P("fixture.go:177:6 flow_call_effect_string__chan_work")
	*p = v
	return v
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:182:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_call_effect_string__chan_work(&x, a)
	sinkString(x)
	close(ctxDone)
}

func flow_call_effect_string__chan() {rt.P("fixture.go:193:6 flow_call_effect_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_call_effect_string__wg_work(p *string, v string) string {rt.P("fixture.go:202:6 flow_call_effect_string__wg_work")
	*p = v
	return v
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:207:6 ctxWgSE")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_call_effect_string__wg_work(&x, a)
	sinkString(x)
	ctxGroup.Done()
}

func flow_call_effect_string__wg() {rt.P("fixture.go:217:6 flow_call_effect_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_2__go_work(p *string, v string) string {rt.P("fixture.go:225:6 ctrl_2__go_work")
	*p = v
	return v
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:230:6 ctxGoSC")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__go_work(&x, a)
	sinkString(x)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:240:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_2__chan_work(p *string, v string) string {rt.P("fixture.go:247:6 ctrl_2__chan_work")
	*p = v
	return v
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:252:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__chan_work(&x, a)
	sinkString(x)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:263:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_2__wg_work(p *string, v string) string {rt.P("fixture.go:272:6 ctrl_2__wg_work")
	*p = v
	return v
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:277:6 ctxWgSC")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__wg_work(&x, a)
	sinkString(x)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:287:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_call_effect__go": flow_call_effect__go,
	"flow_call_effect__chan": flow_call_effect__chan,
	"flow_call_effect__wg": flow_call_effect__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_call_effect_string__go": flow_call_effect_string__go,
	"flow_call_effect_string__chan": flow_call_effect_string__chan,
	"flow_call_effect_string__wg": flow_call_effect_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
