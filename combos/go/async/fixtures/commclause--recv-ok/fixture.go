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
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
	close(ctxDone)
}

func flow_recv_ok_value__go() {rt.P("fixture.go:38:6 flow_recv_ok_value__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:45:6 ctxChanE")
	ctxSrc := <-ctxCh
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
	close(ctxDone)
}

func flow_recv_ok_value__chan() {rt.P("fixture.go:69:6 flow_recv_ok_value__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:78:6 ctxWgE")
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
	ctxGroup.Done()
}

func flow_recv_ok_value__wg() {rt.P("fixture.go:101:6 flow_recv_ok_value__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:109:6 ctxGoC")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:132:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:139:6 ctxChanC")
	ctxSrc := <-ctxCh
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:163:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:172:6 ctxWgC")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := 0
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:195:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:203:6 ctxGoSE")
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
	close(ctxDone)
}

func flow_recv_ok_value_string__go() {rt.P("fixture.go:226:6 flow_recv_ok_value_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:233:6 ctxChanSE")
	ctxSrc := <-ctxCh
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
	close(ctxDone)
}

func flow_recv_ok_value_string__chan() {rt.P("fixture.go:257:6 flow_recv_ok_value_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:266:6 ctxWgSE")
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
	ctxGroup.Done()
}

func flow_recv_ok_value_string__wg() {rt.P("fixture.go:289:6 flow_recv_ok_value_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:297:6 ctxGoSC")
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:320:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:327:6 ctxChanSC")
	ctxSrc := <-ctxCh
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:351:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:360:6 ctxWgSC")
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	close(ch)
	r := ""
	select {
	case v, ok := <-ch:
		if ok {
			r = v
		} else {
			r = b
		}
	}
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:383:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_recv_ok_value__go": flow_recv_ok_value__go,
	"flow_recv_ok_value__chan": flow_recv_ok_value__chan,
	"flow_recv_ok_value__wg": flow_recv_ok_value__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_recv_ok_value_string__go": flow_recv_ok_value_string__go,
	"flow_recv_ok_value_string__chan": flow_recv_ok_value_string__chan,
	"flow_recv_ok_value_string__wg": flow_recv_ok_value_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
