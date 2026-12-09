package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_panic_value__go_recover(a int) (r int) {rt.P("fixture.go:15:6 flow_panic_value__go_recover")
	defer func() {rt.P("fixture.go:16:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:23:6 ctxGoE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__go_recover(a)
	sink(r)
	close(ctxDone)
}

func flow_panic_value__go() {rt.P("fixture.go:32:6 flow_panic_value__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flow_panic_value__chan_recover(a int) (r int) {rt.P("fixture.go:39:6 flow_panic_value__chan_recover")
	defer func() {rt.P("fixture.go:40:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:47:6 ctxChanE")
	ctxSrc := <-ctxCh
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__chan_recover(a)
	sink(r)
	close(ctxDone)
}

func flow_panic_value__chan() {rt.P("fixture.go:57:6 flow_panic_value__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_panic_value__wg_recover(a int) (r int) {rt.P("fixture.go:66:6 flow_panic_value__wg_recover")
	defer func() {rt.P("fixture.go:67:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:74:6 ctxWgE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__wg_recover(a)
	sink(r)
	ctxGroup.Done()
}

func flow_panic_value__wg() {rt.P("fixture.go:83:6 flow_panic_value__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_1__go_recover(a int) (r int) {rt.P("fixture.go:91:6 ctrl_1__go_recover")
	defer func() {rt.P("fixture.go:92:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:99:6 ctxGoC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__go_recover(a)
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:108:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_1__chan_recover(a int) (r int) {rt.P("fixture.go:115:6 ctrl_1__chan_recover")
	defer func() {rt.P("fixture.go:116:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:123:6 ctxChanC")
	ctxSrc := <-ctxCh
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__chan_recover(a)
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:133:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_1__wg_recover(a int) (r int) {rt.P("fixture.go:142:6 ctrl_1__wg_recover")
	defer func() {rt.P("fixture.go:143:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:150:6 ctxWgC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__wg_recover(a)
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:159:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flow_panic_value_string__go_recover(a string) (r string) {rt.P("fixture.go:167:6 flow_panic_value_string__go_recover")
	defer func() {rt.P("fixture.go:168:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:175:6 ctxGoSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_panic_value_string__go_recover(a)
	sinkString(r)
	close(ctxDone)
}

func flow_panic_value_string__go() {rt.P("fixture.go:184:6 flow_panic_value_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flow_panic_value_string__chan_recover(a string) (r string) {rt.P("fixture.go:191:6 flow_panic_value_string__chan_recover")
	defer func() {rt.P("fixture.go:192:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:199:6 ctxChanSE")
	ctxSrc := <-ctxCh
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_panic_value_string__chan_recover(a)
	sinkString(r)
	close(ctxDone)
}

func flow_panic_value_string__chan() {rt.P("fixture.go:209:6 flow_panic_value_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_panic_value_string__wg_recover(a string) (r string) {rt.P("fixture.go:218:6 flow_panic_value_string__wg_recover")
	defer func() {rt.P("fixture.go:219:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:226:6 ctxWgSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_panic_value_string__wg_recover(a)
	sinkString(r)
	ctxGroup.Done()
}

func flow_panic_value_string__wg() {rt.P("fixture.go:235:6 flow_panic_value_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_2__go_recover(a string) (r string) {rt.P("fixture.go:243:6 ctrl_2__go_recover")
	defer func() {rt.P("fixture.go:244:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:251:6 ctxGoSC")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__go_recover(a)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:260:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_2__chan_recover(a string) (r string) {rt.P("fixture.go:267:6 ctrl_2__chan_recover")
	defer func() {rt.P("fixture.go:268:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:275:6 ctxChanSC")
	ctxSrc := <-ctxCh
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__chan_recover(a)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:285:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_2__wg_recover(a string) (r string) {rt.P("fixture.go:294:6 ctrl_2__wg_recover")
	defer func() {rt.P("fixture.go:295:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:302:6 ctxWgSC")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__wg_recover(a)
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:311:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_panic_value__go": flow_panic_value__go,
	"flow_panic_value__chan": flow_panic_value__chan,
	"flow_panic_value__wg": flow_panic_value__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_panic_value_string__go": flow_panic_value_string__go,
	"flow_panic_value_string__chan": flow_panic_value_string__chan,
	"flow_panic_value_string__wg": flow_panic_value_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
