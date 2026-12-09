package main

import (
	"errors"
	"sync"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_is_method__go_is struct{ n int }

func (e flow_is_method__go_is) Error() string {rt.P("fixture.go:18:32 flow_is_method__go_is.Error")
	return "is"
}

func (e flow_is_method__go_is) Is(t error) bool {rt.P("fixture.go:22:32 flow_is_method__go_is.Is")
	return flow_is_method__go_odd(e.n)
}

func flow_is_method__go_odd(v any) bool {rt.P("fixture.go:26:6 flow_is_method__go_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxGoI(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:36:6 ctxGoI")
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__go_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
	close(ctxDone)
}

func flow_is_method__go() {rt.P("fixture.go:51:6 flow_is_method__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoI(ctxS, ctxDone)
	<-ctxDone
}

type flow_is_method__chan_is struct{ n int }

func (e flow_is_method__chan_is) Error() string {rt.P("fixture.go:60:34 flow_is_method__chan_is.Error")
	return "is"
}

func (e flow_is_method__chan_is) Is(t error) bool {rt.P("fixture.go:64:34 flow_is_method__chan_is.Is")
	return flow_is_method__chan_odd(e.n)
}

func flow_is_method__chan_odd(v any) bool {rt.P("fixture.go:68:6 flow_is_method__chan_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxChanI(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:78:6 ctxChanI")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__chan_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
	close(ctxDone)
}

func flow_is_method__chan() {rt.P("fixture.go:94:6 flow_is_method__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanI(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_is_method__wg_is struct{ n int }

func (e flow_is_method__wg_is) Error() string {rt.P("fixture.go:105:32 flow_is_method__wg_is.Error")
	return "is"
}

func (e flow_is_method__wg_is) Is(t error) bool {rt.P("fixture.go:109:32 flow_is_method__wg_is.Is")
	return flow_is_method__wg_odd(e.n)
}

func flow_is_method__wg_odd(v any) bool {rt.P("fixture.go:113:6 flow_is_method__wg_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxWgI(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:123:6 ctxWgI")
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__wg_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
	ctxGroup.Done()
}

func flow_is_method__wg() {rt.P("fixture.go:138:6 flow_is_method__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgI(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_1__go_is struct{ n int }

func (e ctrl_1__go_is) Error() string {rt.P("fixture.go:148:24 ctrl_1__go_is.Error")
	return "is"
}

func (e ctrl_1__go_is) Is(t error) bool {rt.P("fixture.go:152:24 ctrl_1__go_is.Is")
	return ctrl_1__go_odd(e.n)
}

func ctrl_1__go_odd(v any) bool {rt.P("fixture.go:156:6 ctrl_1__go_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:166:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__go_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:181:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_1__chan_is struct{ n int }

func (e ctrl_1__chan_is) Error() string {rt.P("fixture.go:190:26 ctrl_1__chan_is.Error")
	return "is"
}

func (e ctrl_1__chan_is) Is(t error) bool {rt.P("fixture.go:194:26 ctrl_1__chan_is.Is")
	return ctrl_1__chan_odd(e.n)
}

func ctrl_1__chan_odd(v any) bool {rt.P("fixture.go:198:6 ctrl_1__chan_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:208:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__chan_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:224:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_1__wg_is struct{ n int }

func (e ctrl_1__wg_is) Error() string {rt.P("fixture.go:235:24 ctrl_1__wg_is.Error")
	return "is"
}

func (e ctrl_1__wg_is) Is(t error) bool {rt.P("fixture.go:239:24 ctrl_1__wg_is.Is")
	return ctrl_1__wg_odd(e.n)
}

func ctrl_1__wg_odd(v any) bool {rt.P("fixture.go:243:6 ctrl_1__wg_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:253:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__wg_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:268:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flow_is_method_string__go_is struct{ n string }

func (e flow_is_method_string__go_is) Error() string {rt.P("fixture.go:278:39 flow_is_method_string__go_is.Error")
	return "is"
}

func (e flow_is_method_string__go_is) Is(t error) bool {rt.P("fixture.go:282:39 flow_is_method_string__go_is.Is")
	return flow_is_method_string__go_odd(e.n)
}

func flow_is_method_string__go_odd(v any) bool {rt.P("fixture.go:286:6 flow_is_method_string__go_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxGoSI(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:296:6 ctxGoSI")
	x := ctxSrc
	u := "c20"
	_ = u
	e := flow_is_method_string__go_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
	close(ctxDone)
}

func flow_is_method_string__go() {rt.P("fixture.go:311:6 flow_is_method_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSI(ctxS, ctxDone)
	<-ctxDone
}

type flow_is_method_string__chan_is struct{ n string }

func (e flow_is_method_string__chan_is) Error() string {rt.P("fixture.go:320:41 flow_is_method_string__chan_is.Error")
	return "is"
}

func (e flow_is_method_string__chan_is) Is(t error) bool {rt.P("fixture.go:324:41 flow_is_method_string__chan_is.Is")
	return flow_is_method_string__chan_odd(e.n)
}

func flow_is_method_string__chan_odd(v any) bool {rt.P("fixture.go:328:6 flow_is_method_string__chan_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxChanSI(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:338:6 ctxChanSI")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	e := flow_is_method_string__chan_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
	close(ctxDone)
}

func flow_is_method_string__chan() {rt.P("fixture.go:354:6 flow_is_method_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSI(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_is_method_string__wg_is struct{ n string }

func (e flow_is_method_string__wg_is) Error() string {rt.P("fixture.go:365:39 flow_is_method_string__wg_is.Error")
	return "is"
}

func (e flow_is_method_string__wg_is) Is(t error) bool {rt.P("fixture.go:369:39 flow_is_method_string__wg_is.Is")
	return flow_is_method_string__wg_odd(e.n)
}

func flow_is_method_string__wg_odd(v any) bool {rt.P("fixture.go:373:6 flow_is_method_string__wg_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxWgSI(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:383:6 ctxWgSI")
	x := ctxSrc
	u := "c20"
	_ = u
	e := flow_is_method_string__wg_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
	ctxGroup.Done()
}

func flow_is_method_string__wg() {rt.P("fixture.go:398:6 flow_is_method_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSI(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_2__go_is struct{ n string }

func (e ctrl_2__go_is) Error() string {rt.P("fixture.go:408:24 ctrl_2__go_is.Error")
	return "is"
}

func (e ctrl_2__go_is) Is(t error) bool {rt.P("fixture.go:412:24 ctrl_2__go_is.Is")
	return ctrl_2__go_odd(e.n)
}

func ctrl_2__go_odd(v any) bool {rt.P("fixture.go:416:6 ctrl_2__go_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:426:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	e := ctrl_2__go_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:441:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_2__chan_is struct{ n string }

func (e ctrl_2__chan_is) Error() string {rt.P("fixture.go:450:26 ctrl_2__chan_is.Error")
	return "is"
}

func (e ctrl_2__chan_is) Is(t error) bool {rt.P("fixture.go:454:26 ctrl_2__chan_is.Is")
	return ctrl_2__chan_odd(e.n)
}

func ctrl_2__chan_odd(v any) bool {rt.P("fixture.go:458:6 ctrl_2__chan_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:468:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	e := ctrl_2__chan_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:484:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_2__wg_is struct{ n string }

func (e ctrl_2__wg_is) Error() string {rt.P("fixture.go:495:24 ctrl_2__wg_is.Error")
	return "is"
}

func (e ctrl_2__wg_is) Is(t error) bool {rt.P("fixture.go:499:24 ctrl_2__wg_is.Is")
	return ctrl_2__wg_odd(e.n)
}

func ctrl_2__wg_odd(v any) bool {rt.P("fixture.go:503:6 ctrl_2__wg_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:513:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	e := ctrl_2__wg_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:528:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_is_method__go": flow_is_method__go,
	"flow_is_method__chan": flow_is_method__chan,
	"flow_is_method__wg": flow_is_method__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_is_method_string__go": flow_is_method_string__go,
	"flow_is_method_string__chan": flow_is_method_string__chan,
	"flow_is_method_string__wg": flow_is_method_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
