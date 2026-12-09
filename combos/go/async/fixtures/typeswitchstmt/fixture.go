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
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
	close(ctxDone)
}

func flow_switch_bound__go() {rt.P("fixture.go:31:6 flow_switch_bound__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:38:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
	close(ctxDone)
}

func flow_switch_bound__chan() {rt.P("fixture.go:55:6 flow_switch_bound__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:64:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
	ctxGroup.Done()
}

func flow_switch_bound__wg() {rt.P("fixture.go:80:6 flow_switch_bound__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:88:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:104:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:111:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:128:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:137:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	var r any = 0
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sink(r.(int))
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:153:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:161:6 ctxGoSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
	close(ctxDone)
}

func flow_switch_bound_string__go() {rt.P("fixture.go:177:6 flow_switch_bound_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:184:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
	close(ctxDone)
}

func flow_switch_bound_string__chan() {rt.P("fixture.go:201:6 flow_switch_bound_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:210:6 ctxWgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
	ctxGroup.Done()
}

func flow_switch_bound_string__wg() {rt.P("fixture.go:226:6 flow_switch_bound_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:234:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:250:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:257:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:274:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:283:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = x
	var r any = ""
	switch v := i.(type) {
	case string:
		r = v
	case int:
		r = v
	}
	sinkString(r.(string))
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:299:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_switch_bound__go": flow_switch_bound__go,
	"flow_switch_bound__chan": flow_switch_bound__chan,
	"flow_switch_bound__wg": flow_switch_bound__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_switch_bound_string__go": flow_switch_bound_string__go,
	"flow_switch_bound_string__chan": flow_switch_bound_string__chan,
	"flow_switch_bound_string__wg": flow_switch_bound_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
