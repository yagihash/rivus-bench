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
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
	close(ctxDone)
}

func flow_three_keep__go() {rt.P("fixture.go:26:6 flow_three_keep__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:33:6 ctxChanE")
	ctxSrc := <-ctxCh
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
	close(ctxDone)
}

func flow_three_keep__chan() {rt.P("fixture.go:45:6 flow_three_keep__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:54:6 ctxWgE")
	s := []int{10, ctxSrc}
	t := s[0:1:1]
	c := 30
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
	ctxGroup.Done()
}

func flow_three_keep__wg() {rt.P("fixture.go:65:6 flow_three_keep__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:73:6 ctxGoC")
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:84:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:91:6 ctxChanC")
	ctxSrc := <-ctxCh
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:103:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:112:6 ctxWgC")
	s := []int{10, 20}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:123:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:131:6 ctxGoSE")
	s := []string{"c10", ctxSrc}
	t := s[0:1:1]
	c := "c30"
	t = append(t, c)
	_ = t
	r := s[1]
	sinkString(r)
	close(ctxDone)
}

func flow_three_keep_string__go() {rt.P("fixture.go:142:6 flow_three_keep_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:149:6 ctxChanSE")
	ctxSrc := <-ctxCh
	s := []string{"c10", ctxSrc}
	t := s[0:1:1]
	c := "c30"
	t = append(t, c)
	_ = t
	r := s[1]
	sinkString(r)
	close(ctxDone)
}

func flow_three_keep_string__chan() {rt.P("fixture.go:161:6 flow_three_keep_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:170:6 ctxWgSE")
	s := []string{"c10", ctxSrc}
	t := s[0:1:1]
	c := "c30"
	t = append(t, c)
	_ = t
	r := s[1]
	sinkString(r)
	ctxGroup.Done()
}

func flow_three_keep_string__wg() {rt.P("fixture.go:181:6 flow_three_keep_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:189:6 ctxGoSC")
	s := []string{"c10", "c20"}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:200:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:207:6 ctxChanSC")
	ctxSrc := <-ctxCh
	s := []string{"c10", "c20"}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:219:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:228:6 ctxWgSC")
	s := []string{"c10", "c20"}
	t := s[0:1:1]
	c := ctxSrc
	t = append(t, c)
	_ = t
	r := s[1]
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:239:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_three_keep__go": flow_three_keep__go,
	"flow_three_keep__chan": flow_three_keep__chan,
	"flow_three_keep__wg": flow_three_keep__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_three_keep_string__go": flow_three_keep_string__go,
	"flow_three_keep_string__chan": flow_three_keep_string__chan,
	"flow_three_keep_string__wg": flow_three_keep_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
