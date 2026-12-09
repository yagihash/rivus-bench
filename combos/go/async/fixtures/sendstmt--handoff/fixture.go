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
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("fixture.go:20:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
	close(ctxDone)
}

func flow_handoff_recv__go() {rt.P("fixture.go:28:6 flow_handoff_recv__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:35:6 ctxChanE")
	ctxSrc := <-ctxCh
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("fixture.go:41:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
	close(ctxDone)
}

func flow_handoff_recv__chan() {rt.P("fixture.go:49:6 flow_handoff_recv__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:58:6 ctxWgE")
	ch := make(chan int)
	a := ctxSrc
	b := 20
	_ = b
	go func() {rt.P("fixture.go:63:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
	ctxGroup.Done()
}

func flow_handoff_recv__wg() {rt.P("fixture.go:71:6 flow_handoff_recv__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:79:6 ctxGoC")
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:84:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:92:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:99:6 ctxChanC")
	ctxSrc := <-ctxCh
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:105:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:113:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:122:6 ctxWgC")
	ch := make(chan int)
	a := 10
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:127:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:135:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:143:6 ctxGoSE")
	ch := make(chan string)
	a := ctxSrc
	b := "c20"
	_ = b
	go func() {rt.P("fixture.go:148:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sinkString(r)
	close(ctxDone)
}

func flow_handoff_recv_string__go() {rt.P("fixture.go:156:6 flow_handoff_recv_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:163:6 ctxChanSE")
	ctxSrc := <-ctxCh
	ch := make(chan string)
	a := ctxSrc
	b := "c20"
	_ = b
	go func() {rt.P("fixture.go:169:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sinkString(r)
	close(ctxDone)
}

func flow_handoff_recv_string__chan() {rt.P("fixture.go:177:6 flow_handoff_recv_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:186:6 ctxWgSE")
	ch := make(chan string)
	a := ctxSrc
	b := "c20"
	_ = b
	go func() {rt.P("fixture.go:191:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sinkString(r)
	ctxGroup.Done()
}

func flow_handoff_recv_string__wg() {rt.P("fixture.go:199:6 flow_handoff_recv_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:207:6 ctxGoSC")
	ch := make(chan string)
	a := "c10"
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:212:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:220:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:227:6 ctxChanSC")
	ctxSrc := <-ctxCh
	ch := make(chan string)
	a := "c10"
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:233:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:241:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:250:6 ctxWgSC")
	ch := make(chan string)
	a := "c10"
	b := ctxSrc
	_ = b
	go func() {rt.P("fixture.go:255:5 func-lit")
		ch <- a
	}()
	r := <-ch
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:263:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_handoff_recv__go": flow_handoff_recv__go,
	"flow_handoff_recv__chan": flow_handoff_recv__chan,
	"flow_handoff_recv__wg": flow_handoff_recv__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_handoff_recv_string__go": flow_handoff_recv_string__go,
	"flow_handoff_recv_string__chan": flow_handoff_recv_string__chan,
	"flow_handoff_recv_string__wg": flow_handoff_recv_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
