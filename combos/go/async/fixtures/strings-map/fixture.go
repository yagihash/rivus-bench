package main

import (
	"strings"
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_map_callback__go_str(v int) string {rt.P("fixture.go:16:6 flow_map_callback__go_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__go_out(m string) int {rt.P("fixture.go:27:6 flow_map_callback__go_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:36:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__go_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:41:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__go_out(m)
	sink(r)
	close(ctxDone)
}

func flow_map_callback__go() {rt.P("fixture.go:49:6 flow_map_callback__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

func flow_map_callback__chan_str(v int) string {rt.P("fixture.go:56:6 flow_map_callback__chan_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__chan_out(m string) int {rt.P("fixture.go:67:6 flow_map_callback__chan_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:76:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__chan_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:82:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__chan_out(m)
	sink(r)
	close(ctxDone)
}

func flow_map_callback__chan() {rt.P("fixture.go:90:6 flow_map_callback__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_map_callback__wg_str(v int) string {rt.P("fixture.go:99:6 flow_map_callback__wg_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__wg_out(m string) int {rt.P("fixture.go:110:6 flow_map_callback__wg_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:119:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__wg_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:124:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__wg_out(m)
	sink(r)
	ctxGroup.Done()
}

func flow_map_callback__wg() {rt.P("fixture.go:132:6 flow_map_callback__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_1__go_str(v int) string {rt.P("fixture.go:140:6 ctrl_1__go_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__go_out(m string) int {rt.P("fixture.go:151:6 ctrl_1__go_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:160:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__go_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:165:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__go_out(m)
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:173:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_1__chan_str(v int) string {rt.P("fixture.go:180:6 ctrl_1__chan_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__chan_out(m string) int {rt.P("fixture.go:191:6 ctrl_1__chan_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:200:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__chan_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:206:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__chan_out(m)
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:214:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_1__wg_str(v int) string {rt.P("fixture.go:223:6 ctrl_1__wg_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__wg_out(m string) int {rt.P("fixture.go:234:6 ctrl_1__wg_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:243:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__wg_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:248:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__wg_out(m)
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:256:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func flow_map_callback_string__go_str(v string) string {rt.P("fixture.go:264:6 flow_map_callback_string__go_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__go_out(m string) string {rt.P("fixture.go:275:6 flow_map_callback_string__go_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:284:6 ctxGoSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flow_map_callback_string__go_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:289:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string__go_out(m)
	sinkString(r)
	close(ctxDone)
}

func flow_map_callback_string__go() {rt.P("fixture.go:297:6 flow_map_callback_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

func flow_map_callback_string__chan_str(v string) string {rt.P("fixture.go:304:6 flow_map_callback_string__chan_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__chan_out(m string) string {rt.P("fixture.go:315:6 flow_map_callback_string__chan_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:324:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	s := flow_map_callback_string__chan_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:330:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string__chan_out(m)
	sinkString(r)
	close(ctxDone)
}

func flow_map_callback_string__chan() {rt.P("fixture.go:338:6 flow_map_callback_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func flow_map_callback_string__wg_str(v string) string {rt.P("fixture.go:347:6 flow_map_callback_string__wg_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__wg_out(m string) string {rt.P("fixture.go:358:6 flow_map_callback_string__wg_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:367:6 ctxWgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flow_map_callback_string__wg_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:372:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string__wg_out(m)
	sinkString(r)
	ctxGroup.Done()
}

func flow_map_callback_string__wg() {rt.P("fixture.go:380:6 flow_map_callback_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctrl_2__go_str(v string) string {rt.P("fixture.go:388:6 ctrl_2__go_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2__go_out(m string) string {rt.P("fixture.go:399:6 ctrl_2__go_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:408:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := ctrl_2__go_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:413:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_2__go_out(m)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:421:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

func ctrl_2__chan_str(v string) string {rt.P("fixture.go:428:6 ctrl_2__chan_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2__chan_out(m string) string {rt.P("fixture.go:439:6 ctrl_2__chan_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:448:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	s := ctrl_2__chan_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:454:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_2__chan_out(m)
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:462:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctrl_2__wg_str(v string) string {rt.P("fixture.go:471:6 ctrl_2__wg_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2__wg_out(m string) string {rt.P("fixture.go:482:6 ctrl_2__wg_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:491:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := ctrl_2__wg_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:496:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_2__wg_out(m)
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:504:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_map_callback__go": flow_map_callback__go,
	"flow_map_callback__chan": flow_map_callback__chan,
	"flow_map_callback__wg": flow_map_callback__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_map_callback_string__go": flow_map_callback_string__go,
	"flow_map_callback_string__chan": flow_map_callback_string__chan,
	"flow_map_callback_string__wg": flow_map_callback_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
