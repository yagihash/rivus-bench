package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:15:6 ctxGoE")
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
	close(ctxDone)
}

func flow_delete_rest__go() {rt.P("fixture.go:23:6 flow_delete_rest__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:30:6 ctxChanE")
	ctxSrc := <-ctxCh
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
	close(ctxDone)
}

func flow_delete_rest__chan() {rt.P("fixture.go:39:6 flow_delete_rest__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:48:6 ctxWgE")
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
	ctxGroup.Done()
}

func flow_delete_rest__wg() {rt.P("fixture.go:56:6 flow_delete_rest__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:64:6 ctxGoC")
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:72:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:79:6 ctxChanC")
	ctxSrc := <-ctxCh
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:88:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:97:6 ctxWgC")
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:105:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:113:6 ctxGoSE")
	m := map[int]string{0: "c10", 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
	close(ctxDone)
}

func flow_delete_rest_string__go() {rt.P("fixture.go:121:6 flow_delete_rest_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:128:6 ctxChanSE")
	ctxSrc := <-ctxCh
	m := map[int]string{0: "c10", 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
	close(ctxDone)
}

func flow_delete_rest_string__chan() {rt.P("fixture.go:137:6 flow_delete_rest_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:146:6 ctxWgSE")
	m := map[int]string{0: "c10", 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
	ctxGroup.Done()
}

func flow_delete_rest_string__wg() {rt.P("fixture.go:154:6 flow_delete_rest_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:162:6 ctxGoSC")
	m := map[int]string{0: ctxSrc, 1: "c20"}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:170:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:177:6 ctxChanSC")
	ctxSrc := <-ctxCh
	m := map[int]string{0: ctxSrc, 1: "c20"}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:186:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:195:6 ctxWgSC")
	m := map[int]string{0: ctxSrc, 1: "c20"}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:203:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_delete_rest__go": flow_delete_rest__go,
	"flow_delete_rest__chan": flow_delete_rest__chan,
	"flow_delete_rest__wg": flow_delete_rest__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_delete_rest_string__go": flow_delete_rest_string__go,
	"flow_delete_rest_string__chan": flow_delete_rest_string__chan,
	"flow_delete_rest_string__wg": flow_delete_rest_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
