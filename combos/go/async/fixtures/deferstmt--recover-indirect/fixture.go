package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_indirect_recover__go_try() any {rt.P("fixture.go:15:6 flow_indirect_recover__go_try")
	return recover()
}

func flow_indirect_recover__go_indirect(a int) (r int) {rt.P("fixture.go:19:6 flow_indirect_recover__go_indirect")
	defer func() {rt.P("fixture.go:20:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:24:8 func-lit")
		x := flow_indirect_recover__go_try()
		_ = x
	}()
	panic(a)
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:31:6 ctxGoE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__go_indirect(a)
	sink(r)
	close(ctxDone)
}

func flow_indirect_recover__go() {rt.P("fixture.go:40:6 flow_indirect_recover__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flow_indirect_recover__chan_try() any {rt.P("fixture.go:47:6 flow_indirect_recover__chan_try")
	return recover()
}

func flow_indirect_recover__chan_indirect(a int) (r int) {rt.P("fixture.go:51:6 flow_indirect_recover__chan_indirect")
	defer func() {rt.P("fixture.go:52:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:56:8 func-lit")
		x := flow_indirect_recover__chan_try()
		_ = x
	}()
	panic(a)
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:63:6 ctxChanE")
	ctxSrc := <-ctxCh
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__chan_indirect(a)
	sink(r)
	close(ctxDone)
}

func flow_indirect_recover__chan() {rt.P("fixture.go:73:6 flow_indirect_recover__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_indirect_recover__wg_try() any {rt.P("fixture.go:82:6 flow_indirect_recover__wg_try")
	return recover()
}

func flow_indirect_recover__wg_indirect(a int) (r int) {rt.P("fixture.go:86:6 flow_indirect_recover__wg_indirect")
	defer func() {rt.P("fixture.go:87:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:91:8 func-lit")
		x := flow_indirect_recover__wg_try()
		_ = x
	}()
	panic(a)
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:98:6 ctxWgE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__wg_indirect(a)
	sink(r)
	ctxGroup.Done()
}

func flow_indirect_recover__wg() {rt.P("fixture.go:107:6 flow_indirect_recover__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_1__go_try() any {rt.P("fixture.go:115:6 ctrl_1__go_try")
	return recover()
}

func ctrl_1__go_indirect(a int) (r int) {rt.P("fixture.go:119:6 ctrl_1__go_indirect")
	defer func() {rt.P("fixture.go:120:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:124:8 func-lit")
		x := ctrl_1__go_try()
		_ = x
	}()
	panic(a)
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:131:6 ctxGoC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__go_indirect(a)
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:140:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_1__chan_try() any {rt.P("fixture.go:147:6 ctrl_1__chan_try")
	return recover()
}

func ctrl_1__chan_indirect(a int) (r int) {rt.P("fixture.go:151:6 ctrl_1__chan_indirect")
	defer func() {rt.P("fixture.go:152:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:156:8 func-lit")
		x := ctrl_1__chan_try()
		_ = x
	}()
	panic(a)
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:163:6 ctxChanC")
	ctxSrc := <-ctxCh
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__chan_indirect(a)
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:173:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_1__wg_try() any {rt.P("fixture.go:182:6 ctrl_1__wg_try")
	return recover()
}

func ctrl_1__wg_indirect(a int) (r int) {rt.P("fixture.go:186:6 ctrl_1__wg_indirect")
	defer func() {rt.P("fixture.go:187:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:191:8 func-lit")
		x := ctrl_1__wg_try()
		_ = x
	}()
	panic(a)
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:198:6 ctxWgC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__wg_indirect(a)
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:207:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flow_indirect_recover_string__go_try() any {rt.P("fixture.go:215:6 flow_indirect_recover_string__go_try")
	return recover()
}

func flow_indirect_recover_string__go_indirect(a string) (r string) {rt.P("fixture.go:219:6 flow_indirect_recover_string__go_indirect")
	defer func() {rt.P("fixture.go:220:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:224:8 func-lit")
		x := flow_indirect_recover_string__go_try()
		_ = x
	}()
	panic(a)
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:231:6 ctxGoSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_indirect_recover_string__go_indirect(a)
	sinkString(r)
	close(ctxDone)
}

func flow_indirect_recover_string__go() {rt.P("fixture.go:240:6 flow_indirect_recover_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flow_indirect_recover_string__chan_try() any {rt.P("fixture.go:247:6 flow_indirect_recover_string__chan_try")
	return recover()
}

func flow_indirect_recover_string__chan_indirect(a string) (r string) {rt.P("fixture.go:251:6 flow_indirect_recover_string__chan_indirect")
	defer func() {rt.P("fixture.go:252:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:256:8 func-lit")
		x := flow_indirect_recover_string__chan_try()
		_ = x
	}()
	panic(a)
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:263:6 ctxChanSE")
	ctxSrc := <-ctxCh
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_indirect_recover_string__chan_indirect(a)
	sinkString(r)
	close(ctxDone)
}

func flow_indirect_recover_string__chan() {rt.P("fixture.go:273:6 flow_indirect_recover_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_indirect_recover_string__wg_try() any {rt.P("fixture.go:282:6 flow_indirect_recover_string__wg_try")
	return recover()
}

func flow_indirect_recover_string__wg_indirect(a string) (r string) {rt.P("fixture.go:286:6 flow_indirect_recover_string__wg_indirect")
	defer func() {rt.P("fixture.go:287:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:291:8 func-lit")
		x := flow_indirect_recover_string__wg_try()
		_ = x
	}()
	panic(a)
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:298:6 ctxWgSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_indirect_recover_string__wg_indirect(a)
	sinkString(r)
	ctxGroup.Done()
}

func flow_indirect_recover_string__wg() {rt.P("fixture.go:307:6 flow_indirect_recover_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_2__go_try() any {rt.P("fixture.go:315:6 ctrl_2__go_try")
	return recover()
}

func ctrl_2__go_indirect(a string) (r string) {rt.P("fixture.go:319:6 ctrl_2__go_indirect")
	defer func() {rt.P("fixture.go:320:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:324:8 func-lit")
		x := ctrl_2__go_try()
		_ = x
	}()
	panic(a)
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:331:6 ctxGoSC")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__go_indirect(a)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:340:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_2__chan_try() any {rt.P("fixture.go:347:6 ctrl_2__chan_try")
	return recover()
}

func ctrl_2__chan_indirect(a string) (r string) {rt.P("fixture.go:351:6 ctrl_2__chan_indirect")
	defer func() {rt.P("fixture.go:352:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:356:8 func-lit")
		x := ctrl_2__chan_try()
		_ = x
	}()
	panic(a)
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:363:6 ctxChanSC")
	ctxSrc := <-ctxCh
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__chan_indirect(a)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:373:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_2__wg_try() any {rt.P("fixture.go:382:6 ctrl_2__wg_try")
	return recover()
}

func ctrl_2__wg_indirect(a string) (r string) {rt.P("fixture.go:386:6 ctrl_2__wg_indirect")
	defer func() {rt.P("fixture.go:387:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:391:8 func-lit")
		x := ctrl_2__wg_try()
		_ = x
	}()
	panic(a)
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:398:6 ctxWgSC")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__wg_indirect(a)
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:407:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_indirect_recover__go": flow_indirect_recover__go,
	"flow_indirect_recover__chan": flow_indirect_recover__chan,
	"flow_indirect_recover__wg": flow_indirect_recover__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_indirect_recover_string__go": flow_indirect_recover_string__go,
	"flow_indirect_recover_string__chan": flow_indirect_recover_string__chan,
	"flow_indirect_recover_string__wg": flow_indirect_recover_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
