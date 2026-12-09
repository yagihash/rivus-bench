package main

import (
	"sort"
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_slice_moved__go_big() int {rt.P("fixture.go:16:6 flow_slice_moved__go_big")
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
	s := []int{flow_slice_moved__go_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:29:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
	close(ctxDone)
}

func flow_slice_moved__go() {rt.P("fixture.go:37:6 flow_slice_moved__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flow_slice_moved__chan_big() int {rt.P("fixture.go:44:6 flow_slice_moved__chan_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:52:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__chan_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:58:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
	close(ctxDone)
}

func flow_slice_moved__chan() {rt.P("fixture.go:66:6 flow_slice_moved__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_slice_moved__wg_big() int {rt.P("fixture.go:75:6 flow_slice_moved__wg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:83:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__wg_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:88:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
	ctxGroup.Done()
}

func flow_slice_moved__wg() {rt.P("fixture.go:96:6 flow_slice_moved__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_1__go_big() int {rt.P("fixture.go:104:6 ctrl_1__go_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:112:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__go_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:117:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:125:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_1__chan_big() int {rt.P("fixture.go:132:6 ctrl_1__chan_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:140:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__chan_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:146:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:154:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_1__wg_big() int {rt.P("fixture.go:163:6 ctrl_1__wg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:171:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__wg_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:176:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:184:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flow_slice_moved_string__go_big() string {rt.P("fixture.go:192:6 flow_slice_moved_string__go_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:200:6 ctxGoSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_slice_moved_string__go_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:205:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
	close(ctxDone)
}

func flow_slice_moved_string__go() {rt.P("fixture.go:213:6 flow_slice_moved_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flow_slice_moved_string__chan_big() string {rt.P("fixture.go:220:6 flow_slice_moved_string__chan_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:228:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_slice_moved_string__chan_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:234:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
	close(ctxDone)
}

func flow_slice_moved_string__chan() {rt.P("fixture.go:242:6 flow_slice_moved_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_slice_moved_string__wg_big() string {rt.P("fixture.go:251:6 flow_slice_moved_string__wg_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:259:6 ctxWgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_slice_moved_string__wg_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:264:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
	ctxGroup.Done()
}

func flow_slice_moved_string__wg() {rt.P("fixture.go:272:6 flow_slice_moved_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_2__go_big() string {rt.P("fixture.go:280:6 ctrl_2__go_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:288:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__go_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:293:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:301:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_2__chan_big() string {rt.P("fixture.go:308:6 ctrl_2__chan_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:316:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__chan_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:322:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:330:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_2__wg_big() string {rt.P("fixture.go:339:6 ctrl_2__wg_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:347:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__wg_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:352:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:360:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_slice_moved__go": flow_slice_moved__go,
	"flow_slice_moved__chan": flow_slice_moved__chan,
	"flow_slice_moved__wg": flow_slice_moved__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_slice_moved_string__go": flow_slice_moved_string__go,
	"flow_slice_moved_string__chan": flow_slice_moved_string__chan,
	"flow_slice_moved_string__wg": flow_slice_moved_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
