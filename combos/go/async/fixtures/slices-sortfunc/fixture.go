package main

import (
	"slices"
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_sortfunc_moved__go_big() int {rt.P("fixture.go:16:6 flow_sortfunc_moved__go_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:24:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__go_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:29:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
	close(ctxDone)
}

func flow_sortfunc_moved__go() {rt.P("fixture.go:43:6 flow_sortfunc_moved__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flow_sortfunc_moved__chan_big() int {rt.P("fixture.go:50:6 flow_sortfunc_moved__chan_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:58:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__chan_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:64:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
	close(ctxDone)
}

func flow_sortfunc_moved__chan() {rt.P("fixture.go:78:6 flow_sortfunc_moved__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_sortfunc_moved__wg_big() int {rt.P("fixture.go:87:6 flow_sortfunc_moved__wg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:95:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__wg_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:100:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
	ctxGroup.Done()
}

func flow_sortfunc_moved__wg() {rt.P("fixture.go:114:6 flow_sortfunc_moved__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_1__go_big() int {rt.P("fixture.go:122:6 ctrl_1__go_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:130:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__go_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:135:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:149:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_1__chan_big() int {rt.P("fixture.go:156:6 ctrl_1__chan_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:164:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__chan_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:170:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:184:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_1__wg_big() int {rt.P("fixture.go:193:6 ctrl_1__wg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:201:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__wg_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:206:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:220:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flow_sortfunc_moved_string__go_big() string {rt.P("fixture.go:228:6 flow_sortfunc_moved_string__go_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:236:6 ctxGoSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sortfunc_moved_string__go_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:241:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
	close(ctxDone)
}

func flow_sortfunc_moved_string__go() {rt.P("fixture.go:255:6 flow_sortfunc_moved_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flow_sortfunc_moved_string__chan_big() string {rt.P("fixture.go:262:6 flow_sortfunc_moved_string__chan_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:270:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sortfunc_moved_string__chan_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:276:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
	close(ctxDone)
}

func flow_sortfunc_moved_string__chan() {rt.P("fixture.go:290:6 flow_sortfunc_moved_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_sortfunc_moved_string__wg_big() string {rt.P("fixture.go:299:6 flow_sortfunc_moved_string__wg_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:307:6 ctxWgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sortfunc_moved_string__wg_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:312:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
	ctxGroup.Done()
}

func flow_sortfunc_moved_string__wg() {rt.P("fixture.go:326:6 flow_sortfunc_moved_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_2__go_big() string {rt.P("fixture.go:334:6 ctrl_2__go_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:342:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__go_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:347:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:361:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_2__chan_big() string {rt.P("fixture.go:368:6 ctrl_2__chan_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:376:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__chan_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:382:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:396:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_2__wg_big() string {rt.P("fixture.go:405:6 ctrl_2__wg_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:413:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__wg_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:418:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:432:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_sortfunc_moved__go": flow_sortfunc_moved__go,
	"flow_sortfunc_moved__chan": flow_sortfunc_moved__chan,
	"flow_sortfunc_moved__wg": flow_sortfunc_moved__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_sortfunc_moved_string__go": flow_sortfunc_moved_string__go,
	"flow_sortfunc_moved_string__chan": flow_sortfunc_moved_string__chan,
	"flow_sortfunc_moved_string__wg": flow_sortfunc_moved_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
