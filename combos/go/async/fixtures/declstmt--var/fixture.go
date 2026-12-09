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
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	sink(y)
	close(ctxDone)
}

func flow_var_init__go() {rt.P("fixture.go:25:6 flow_var_init__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:32:6 ctxChanE")
	ctxSrc := <-ctxCh
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	sink(y)
	close(ctxDone)
}

func flow_var_init__chan() {rt.P("fixture.go:43:6 flow_var_init__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:52:6 ctxWgE")
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	sink(y)
	ctxGroup.Done()
}

func flow_var_init__wg() {rt.P("fixture.go:62:6 flow_var_init__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:70:6 ctxGoC")
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	sink(y)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:80:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:87:6 ctxChanC")
	ctxSrc := <-ctxCh
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	sink(y)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:98:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:107:6 ctxWgC")
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	sink(y)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:117:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:125:6 ctxGoSE")
	var (
		y = ctxSrc
		z = "c20"
	)
	_ = z
	sinkString(y)
	close(ctxDone)
}

func flow_var_init_string__go() {rt.P("fixture.go:135:6 flow_var_init_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:142:6 ctxChanSE")
	ctxSrc := <-ctxCh
	var (
		y = ctxSrc
		z = "c20"
	)
	_ = z
	sinkString(y)
	close(ctxDone)
}

func flow_var_init_string__chan() {rt.P("fixture.go:153:6 flow_var_init_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:162:6 ctxWgSE")
	var (
		y = ctxSrc
		z = "c20"
	)
	_ = z
	sinkString(y)
	ctxGroup.Done()
}

func flow_var_init_string__wg() {rt.P("fixture.go:172:6 flow_var_init_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:180:6 ctxGoSC")
	var (
		y = "c10"
		z = ctxSrc
	)
	_ = z
	sinkString(y)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:190:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:197:6 ctxChanSC")
	ctxSrc := <-ctxCh
	var (
		y = "c10"
		z = ctxSrc
	)
	_ = z
	sinkString(y)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:208:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:217:6 ctxWgSC")
	var (
		y = "c10"
		z = ctxSrc
	)
	_ = z
	sinkString(y)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:227:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_var_init__go": flow_var_init__go,
	"flow_var_init__chan": flow_var_init__chan,
	"flow_var_init__wg": flow_var_init__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_var_init_string__go": flow_var_init_string__go,
	"flow_var_init_string__chan": flow_var_init_string__chan,
	"flow_var_init_string__wg": flow_var_init_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
