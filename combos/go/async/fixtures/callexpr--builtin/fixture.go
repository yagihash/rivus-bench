package main

import (
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowHiflow_builtin_append__go() int {rt.P("fixture.go:15:6 flowHiflow_builtin_append__go")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:26:6 ctxGoE")
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__go()
	lo := min(top, c)
	sink(hi + lo)
	close(ctxDone)
}

func flow_builtin_append__go() {rt.P("fixture.go:42:6 flow_builtin_append__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flowHiflow_builtin_append__chan() int {rt.P("fixture.go:49:6 flowHiflow_builtin_append__chan")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:60:6 ctxChanE")
	ctxSrc := <-ctxCh
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__chan()
	lo := min(top, c)
	sink(hi + lo)
	close(ctxDone)
}

func flow_builtin_append__chan() {rt.P("fixture.go:77:6 flow_builtin_append__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowHiflow_builtin_append__wg() int {rt.P("fixture.go:86:6 flowHiflow_builtin_append__wg")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:97:6 ctxWgE")
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__wg()
	lo := min(top, c)
	sink(hi + lo)
	ctxGroup.Done()
}

func flow_builtin_append__wg() {rt.P("fixture.go:113:6 flow_builtin_append__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowHictrl_1__go() int {rt.P("fixture.go:121:6 flowHictrl_1__go")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:132:6 ctxGoC")
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__go()
	lo := min(top, c)
	sink(hi + lo)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:148:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func flowHictrl_1__chan() int {rt.P("fixture.go:155:6 flowHictrl_1__chan")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:166:6 ctxChanC")
	ctxSrc := <-ctxCh
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__chan()
	lo := min(top, c)
	sink(hi + lo)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:183:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowHictrl_1__wg() int {rt.P("fixture.go:192:6 flowHictrl_1__wg")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:203:6 ctxWgC")
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__wg()
	lo := min(top, c)
	sink(hi + lo)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:219:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowHiflow_builtin_append_string__go() string {rt.P("fixture.go:227:6 flowHiflow_builtin_append_string__go")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:238:6 ctxGoSE")
	a := ctxSrc
	b := "c20"
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append_string__go()
	lo := min(top, c)
	sinkString(hi + lo)
	close(ctxDone)
}

func flow_builtin_append_string__go() {rt.P("fixture.go:254:6 flow_builtin_append_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flowHiflow_builtin_append_string__chan() string {rt.P("fixture.go:261:6 flowHiflow_builtin_append_string__chan")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:272:6 ctxChanSE")
	ctxSrc := <-ctxCh
	a := ctxSrc
	b := "c20"
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append_string__chan()
	lo := min(top, c)
	sinkString(hi + lo)
	close(ctxDone)
}

func flow_builtin_append_string__chan() {rt.P("fixture.go:289:6 flow_builtin_append_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowHiflow_builtin_append_string__wg() string {rt.P("fixture.go:298:6 flowHiflow_builtin_append_string__wg")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:309:6 ctxWgSE")
	a := ctxSrc
	b := "c20"
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append_string__wg()
	lo := min(top, c)
	sinkString(hi + lo)
	ctxGroup.Done()
}

func flow_builtin_append_string__wg() {rt.P("fixture.go:325:6 flow_builtin_append_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flowHictrl_2__go() string {rt.P("fixture.go:333:6 flowHictrl_2__go")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:344:6 ctxGoSC")
	a := "c10"
	b := "c20"
	c := "c50"
	u := ctxSrc
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_2__go()
	lo := min(top, c)
	sinkString(hi + lo)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:360:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func flowHictrl_2__chan() string {rt.P("fixture.go:367:6 flowHictrl_2__chan")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:378:6 ctxChanSC")
	ctxSrc := <-ctxCh
	a := "c10"
	b := "c20"
	c := "c50"
	u := ctxSrc
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_2__chan()
	lo := min(top, c)
	sinkString(hi + lo)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:395:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flowHictrl_2__wg() string {rt.P("fixture.go:404:6 flowHictrl_2__wg")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:415:6 ctxWgSC")
	a := "c10"
	b := "c20"
	c := "c50"
	u := ctxSrc
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_2__wg()
	lo := min(top, c)
	sinkString(hi + lo)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:431:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_builtin_append__go": flow_builtin_append__go,
	"flow_builtin_append__chan": flow_builtin_append__chan,
	"flow_builtin_append__wg": flow_builtin_append__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_builtin_append_string__go": flow_builtin_append_string__go,
	"flow_builtin_append_string__chan": flow_builtin_append_string__chan,
	"flow_builtin_append_string__wg": flow_builtin_append_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
