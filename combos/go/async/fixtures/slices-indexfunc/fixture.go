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

func flow_indexfunc_predicate__go_neg(v int) bool {rt.P("fixture.go:16:6 flow_indexfunc_predicate__go_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__go_seven() int {rt.P("fixture.go:23:6 flow_indexfunc_predicate__go_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxGoI(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:31:6 ctxGoI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__go_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:36:27 func-lit")
		return flow_indexfunc_predicate__go_neg(v)
	})
	sink(i)
	close(ctxDone)
}

func flow_indexfunc_predicate__go() {rt.P("fixture.go:43:6 flow_indexfunc_predicate__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoI(ctxS, ctxDone)
	<-ctxDone
}

func flow_indexfunc_predicate__chan_neg(v int) bool {rt.P("fixture.go:50:6 flow_indexfunc_predicate__chan_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__chan_seven() int {rt.P("fixture.go:57:6 flow_indexfunc_predicate__chan_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxChanI(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:65:6 ctxChanI")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__chan_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:71:27 func-lit")
		return flow_indexfunc_predicate__chan_neg(v)
	})
	sink(i)
	close(ctxDone)
}

func flow_indexfunc_predicate__chan() {rt.P("fixture.go:78:6 flow_indexfunc_predicate__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanI(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_indexfunc_predicate__wg_neg(v int) bool {rt.P("fixture.go:87:6 flow_indexfunc_predicate__wg_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__wg_seven() int {rt.P("fixture.go:94:6 flow_indexfunc_predicate__wg_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxWgI(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:102:6 ctxWgI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__wg_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:107:27 func-lit")
		return flow_indexfunc_predicate__wg_neg(v)
	})
	sink(i)
	ctxGroup.Done()
}

func flow_indexfunc_predicate__wg() {rt.P("fixture.go:114:6 flow_indexfunc_predicate__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgI(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_1__go_neg(v int) bool {rt.P("fixture.go:122:6 ctrl_1__go_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__go_seven() int {rt.P("fixture.go:129:6 ctrl_1__go_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:137:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__go_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:142:27 func-lit")
		return ctrl_1__go_neg(v)
	})
	sink(i)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:149:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_1__chan_neg(v int) bool {rt.P("fixture.go:156:6 ctrl_1__chan_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__chan_seven() int {rt.P("fixture.go:163:6 ctrl_1__chan_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:171:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__chan_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:177:27 func-lit")
		return ctrl_1__chan_neg(v)
	})
	sink(i)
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

func ctrl_1__wg_neg(v int) bool {rt.P("fixture.go:193:6 ctrl_1__wg_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__wg_seven() int {rt.P("fixture.go:200:6 ctrl_1__wg_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:208:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__wg_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:213:27 func-lit")
		return ctrl_1__wg_neg(v)
	})
	sink(i)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:220:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flow_indexfunc_predicate_string__go_neg(v string) bool {rt.P("fixture.go:228:6 flow_indexfunc_predicate_string__go_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string__go_seven() string {rt.P("fixture.go:235:6 flow_indexfunc_predicate_string__go_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctxGoSI(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:243:6 ctxGoSI")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_indexfunc_predicate_string__go_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:248:27 func-lit")
		return flow_indexfunc_predicate_string__go_neg(v)
	})
	sink(i)
	close(ctxDone)
}

func flow_indexfunc_predicate_string__go() {rt.P("fixture.go:255:6 flow_indexfunc_predicate_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSI(ctxS, ctxDone)
	<-ctxDone
}

func flow_indexfunc_predicate_string__chan_neg(v string) bool {rt.P("fixture.go:262:6 flow_indexfunc_predicate_string__chan_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string__chan_seven() string {rt.P("fixture.go:269:6 flow_indexfunc_predicate_string__chan_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctxChanSI(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:277:6 ctxChanSI")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_indexfunc_predicate_string__chan_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:283:27 func-lit")
		return flow_indexfunc_predicate_string__chan_neg(v)
	})
	sink(i)
	close(ctxDone)
}

func flow_indexfunc_predicate_string__chan() {rt.P("fixture.go:290:6 flow_indexfunc_predicate_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSI(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_indexfunc_predicate_string__wg_neg(v string) bool {rt.P("fixture.go:299:6 flow_indexfunc_predicate_string__wg_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string__wg_seven() string {rt.P("fixture.go:306:6 flow_indexfunc_predicate_string__wg_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctxWgSI(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:314:6 ctxWgSI")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_indexfunc_predicate_string__wg_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:319:27 func-lit")
		return flow_indexfunc_predicate_string__wg_neg(v)
	})
	sink(i)
	ctxGroup.Done()
}

func flow_indexfunc_predicate_string__wg() {rt.P("fixture.go:326:6 flow_indexfunc_predicate_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSI(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_2__go_neg(v string) bool {rt.P("fixture.go:334:6 ctrl_2__go_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2__go_seven() string {rt.P("fixture.go:341:6 ctrl_2__go_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:349:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__go_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:354:27 func-lit")
		return ctrl_2__go_neg(v)
	})
	sink(i)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:361:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_2__chan_neg(v string) bool {rt.P("fixture.go:368:6 ctrl_2__chan_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2__chan_seven() string {rt.P("fixture.go:375:6 ctrl_2__chan_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:383:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__chan_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:389:27 func-lit")
		return ctrl_2__chan_neg(v)
	})
	sink(i)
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

func ctrl_2__wg_neg(v string) bool {rt.P("fixture.go:405:6 ctrl_2__wg_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2__wg_seven() string {rt.P("fixture.go:412:6 ctrl_2__wg_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:420:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__wg_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:425:27 func-lit")
		return ctrl_2__wg_neg(v)
	})
	sink(i)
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
	"flow_indexfunc_predicate__go": flow_indexfunc_predicate__go,
	"flow_indexfunc_predicate__chan": flow_indexfunc_predicate__chan,
	"flow_indexfunc_predicate__wg": flow_indexfunc_predicate__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_indexfunc_predicate_string__go": flow_indexfunc_predicate_string__go,
	"flow_indexfunc_predicate_string__chan": flow_indexfunc_predicate_string__chan,
	"flow_indexfunc_predicate_string__wg": flow_indexfunc_predicate_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
