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
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:18:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
	close(ctxDone)
}

func flow_loopvar_first__go() {rt.P("fixture.go:27:6 flow_loopvar_first__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:34:6 ctxChanE")
	ctxSrc := <-ctxCh
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:38:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
	close(ctxDone)
}

func flow_loopvar_first__chan() {rt.P("fixture.go:47:6 flow_loopvar_first__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:56:6 ctxWgE")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:59:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
	ctxGroup.Done()
}

func flow_loopvar_first__wg() {rt.P("fixture.go:68:6 flow_loopvar_first__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:76:6 ctxGoC")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:79:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:88:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:95:6 ctxChanC")
	ctxSrc := <-ctxCh
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:99:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:108:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:117:6 ctxWgC")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:120:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:129:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:137:6 ctxGoSE")
	var fs []func() string
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("fixture.go:140:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
	close(ctxDone)
}

func flow_loopvar_first_string__go() {rt.P("fixture.go:149:6 flow_loopvar_first_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:156:6 ctxChanSE")
	ctxSrc := <-ctxCh
	var fs []func() string
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("fixture.go:160:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
	close(ctxDone)
}

func flow_loopvar_first_string__chan() {rt.P("fixture.go:169:6 flow_loopvar_first_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:178:6 ctxWgSE")
	var fs []func() string
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("fixture.go:181:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
	ctxGroup.Done()
}

func flow_loopvar_first_string__wg() {rt.P("fixture.go:190:6 flow_loopvar_first_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:198:6 ctxGoSC")
	var fs []func() string
	for i, v := 0, "c10"; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() string {rt.P("fixture.go:201:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:210:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:217:6 ctxChanSC")
	ctxSrc := <-ctxCh
	var fs []func() string
	for i, v := 0, "c10"; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() string {rt.P("fixture.go:221:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:230:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:239:6 ctxWgSC")
	var fs []func() string
	for i, v := 0, "c10"; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() string {rt.P("fixture.go:242:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:251:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_loopvar_first__go": flow_loopvar_first__go,
	"flow_loopvar_first__chan": flow_loopvar_first__chan,
	"flow_loopvar_first__wg": flow_loopvar_first__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_loopvar_first_string__go": flow_loopvar_first_string__go,
	"flow_loopvar_first_string__chan": flow_loopvar_first_string__chan,
	"flow_loopvar_first_string__wg": flow_loopvar_first_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
