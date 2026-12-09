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
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	sink(r)
	close(ctxDone)
}

func flow_index_key__go() {rt.P("fixture.go:22:6 flow_index_key__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:29:6 ctxChanE")
	ctxSrc := <-ctxCh
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	sink(r)
	close(ctxDone)
}

func flow_index_key__chan() {rt.P("fixture.go:37:6 flow_index_key__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:46:6 ctxWgE")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	sink(r)
	ctxGroup.Done()
}

func flow_index_key__wg() {rt.P("fixture.go:53:6 flow_index_key__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:61:6 ctxGoC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:68:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:75:6 ctxChanC")
	ctxSrc := <-ctxCh
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:83:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:92:6 ctxWgC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:99:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:107:6 ctxGoSE")
	s := []string{2: ctxSrc, 0: "c20"}
	r := s[2]
	sinkString(r)
	close(ctxDone)
}

func flow_index_key_string__go() {rt.P("fixture.go:114:6 flow_index_key_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:121:6 ctxChanSE")
	ctxSrc := <-ctxCh
	s := []string{2: ctxSrc, 0: "c20"}
	r := s[2]
	sinkString(r)
	close(ctxDone)
}

func flow_index_key_string__chan() {rt.P("fixture.go:129:6 flow_index_key_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:138:6 ctxWgSE")
	s := []string{2: ctxSrc, 0: "c20"}
	r := s[2]
	sinkString(r)
	ctxGroup.Done()
}

func flow_index_key_string__wg() {rt.P("fixture.go:145:6 flow_index_key_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:153:6 ctxGoSC")
	s := []string{2: "c10", 0: ctxSrc}
	r := s[2]
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:160:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:167:6 ctxChanSC")
	ctxSrc := <-ctxCh
	s := []string{2: "c10", 0: ctxSrc}
	r := s[2]
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:175:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:184:6 ctxWgSC")
	s := []string{2: "c10", 0: ctxSrc}
	r := s[2]
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:191:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_index_key__go": flow_index_key__go,
	"flow_index_key__chan": flow_index_key__chan,
	"flow_index_key__wg": flow_index_key__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_index_key_string__go": flow_index_key_string__go,
	"flow_index_key_string__chan": flow_index_key_string__chan,
	"flow_index_key_string__wg": flow_index_key_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
