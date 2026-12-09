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

type flow_sort_moved__go_by []int

func (s flow_sort_moved__go_by) Len() int {rt.P("fixture.go:18:33 flow_sort_moved__go_by.Len")
	return len(s)
}

func (s flow_sort_moved__go_by) Less(i, j int) bool {rt.P("fixture.go:22:33 flow_sort_moved__go_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__go_by) Swap(i, j int) {rt.P("fixture.go:26:33 flow_sort_moved__go_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__go_big() int {rt.P("fixture.go:30:6 flow_sort_moved__go_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxGoE(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:38:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__go_big(), x}
	b := flow_sort_moved__go_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
	close(ctxDone)
}

func flow_sort_moved__go() {rt.P("fixture.go:50:6 flow_sort_moved__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoE(ctxS, ctxDone)
	<-ctxDone
}

type flow_sort_moved__chan_by []int

func (s flow_sort_moved__chan_by) Len() int {rt.P("fixture.go:59:35 flow_sort_moved__chan_by.Len")
	return len(s)
}

func (s flow_sort_moved__chan_by) Less(i, j int) bool {rt.P("fixture.go:63:35 flow_sort_moved__chan_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__chan_by) Swap(i, j int) {rt.P("fixture.go:67:35 flow_sort_moved__chan_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__chan_big() int {rt.P("fixture.go:71:6 flow_sort_moved__chan_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxChanE(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:79:6 ctxChanE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__chan_big(), x}
	b := flow_sort_moved__chan_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
	close(ctxDone)
}

func flow_sort_moved__chan() {rt.P("fixture.go:92:6 flow_sort_moved__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_sort_moved__wg_by []int

func (s flow_sort_moved__wg_by) Len() int {rt.P("fixture.go:103:33 flow_sort_moved__wg_by.Len")
	return len(s)
}

func (s flow_sort_moved__wg_by) Less(i, j int) bool {rt.P("fixture.go:107:33 flow_sort_moved__wg_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__wg_by) Swap(i, j int) {rt.P("fixture.go:111:33 flow_sort_moved__wg_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__wg_big() int {rt.P("fixture.go:115:6 flow_sort_moved__wg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxWgE(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:123:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__wg_big(), x}
	b := flow_sort_moved__wg_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
	ctxGroup.Done()
}

func flow_sort_moved__wg() {rt.P("fixture.go:135:6 flow_sort_moved__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_1__go_by []int

func (s ctrl_1__go_by) Len() int {rt.P("fixture.go:145:24 ctrl_1__go_by.Len")
	return len(s)
}

func (s ctrl_1__go_by) Less(i, j int) bool {rt.P("fixture.go:149:24 ctrl_1__go_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__go_by) Swap(i, j int) {rt.P("fixture.go:153:24 ctrl_1__go_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__go_big() int {rt.P("fixture.go:157:6 ctrl_1__go_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:165:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__go_big(), x}
	b := ctrl_1__go_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:177:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_1__chan_by []int

func (s ctrl_1__chan_by) Len() int {rt.P("fixture.go:186:26 ctrl_1__chan_by.Len")
	return len(s)
}

func (s ctrl_1__chan_by) Less(i, j int) bool {rt.P("fixture.go:190:26 ctrl_1__chan_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__chan_by) Swap(i, j int) {rt.P("fixture.go:194:26 ctrl_1__chan_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__chan_big() int {rt.P("fixture.go:198:6 ctrl_1__chan_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:206:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__chan_big(), x}
	b := ctrl_1__chan_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:219:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_1__wg_by []int

func (s ctrl_1__wg_by) Len() int {rt.P("fixture.go:230:24 ctrl_1__wg_by.Len")
	return len(s)
}

func (s ctrl_1__wg_by) Less(i, j int) bool {rt.P("fixture.go:234:24 ctrl_1__wg_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__wg_by) Swap(i, j int) {rt.P("fixture.go:238:24 ctrl_1__wg_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__wg_big() int {rt.P("fixture.go:242:6 ctrl_1__wg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:250:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__wg_big(), x}
	b := ctrl_1__wg_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:262:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type flow_sort_moved_string__go_by []string

func (s flow_sort_moved_string__go_by) Len() int {rt.P("fixture.go:272:40 flow_sort_moved_string__go_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__go_by) Less(i, j int) bool {rt.P("fixture.go:276:40 flow_sort_moved_string__go_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__go_by) Swap(i, j int) {rt.P("fixture.go:280:40 flow_sort_moved_string__go_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__go_big() string {rt.P("fixture.go:284:6 flow_sort_moved_string__go_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxGoSE(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:292:6 ctxGoSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string__go_big(), x}
	b := flow_sort_moved_string__go_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
	close(ctxDone)
}

func flow_sort_moved_string__go() {rt.P("fixture.go:304:6 flow_sort_moved_string__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSE(ctxS, ctxDone)
	<-ctxDone
}

type flow_sort_moved_string__chan_by []string

func (s flow_sort_moved_string__chan_by) Len() int {rt.P("fixture.go:313:42 flow_sort_moved_string__chan_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__chan_by) Less(i, j int) bool {rt.P("fixture.go:317:42 flow_sort_moved_string__chan_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__chan_by) Swap(i, j int) {rt.P("fixture.go:321:42 flow_sort_moved_string__chan_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__chan_big() string {rt.P("fixture.go:325:6 flow_sort_moved_string__chan_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxChanSE(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:333:6 ctxChanSE")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string__chan_big(), x}
	b := flow_sort_moved_string__chan_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
	close(ctxDone)
}

func flow_sort_moved_string__chan() {rt.P("fixture.go:346:6 flow_sort_moved_string__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSE(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type flow_sort_moved_string__wg_by []string

func (s flow_sort_moved_string__wg_by) Len() int {rt.P("fixture.go:357:40 flow_sort_moved_string__wg_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__wg_by) Less(i, j int) bool {rt.P("fixture.go:361:40 flow_sort_moved_string__wg_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__wg_by) Swap(i, j int) {rt.P("fixture.go:365:40 flow_sort_moved_string__wg_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__wg_big() string {rt.P("fixture.go:369:6 flow_sort_moved_string__wg_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxWgSE(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:377:6 ctxWgSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string__wg_big(), x}
	b := flow_sort_moved_string__wg_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
	ctxGroup.Done()
}

func flow_sort_moved_string__wg() {rt.P("fixture.go:389:6 flow_sort_moved_string__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSE(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

type ctrl_2__go_by []string

func (s ctrl_2__go_by) Len() int {rt.P("fixture.go:399:24 ctrl_2__go_by.Len")
	return len(s)
}

func (s ctrl_2__go_by) Less(i, j int) bool {rt.P("fixture.go:403:24 ctrl_2__go_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2__go_by) Swap(i, j int) {rt.P("fixture.go:407:24 ctrl_2__go_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2__go_big() string {rt.P("fixture.go:411:6 ctrl_2__go_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxGoSC(ctxSrc string, ctxDone chan struct{}) {rt.P("fixture.go:419:6 ctxGoSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__go_big(), x}
	b := ctrl_2__go_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__go() {rt.P("fixture.go:431:6 ctrl_2__go")
	ctxS := sourceString()
	ctxDone := make(chan struct{})
	go ctxGoSC(ctxS, ctxDone)
	<-ctxDone
}

type ctrl_2__chan_by []string

func (s ctrl_2__chan_by) Len() int {rt.P("fixture.go:440:26 ctrl_2__chan_by.Len")
	return len(s)
}

func (s ctrl_2__chan_by) Less(i, j int) bool {rt.P("fixture.go:444:26 ctrl_2__chan_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2__chan_by) Swap(i, j int) {rt.P("fixture.go:448:26 ctrl_2__chan_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2__chan_big() string {rt.P("fixture.go:452:6 ctrl_2__chan_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxChanSC(ctxCh chan string, ctxDone chan struct{}) {rt.P("fixture.go:460:6 ctxChanSC")
	ctxSrc := <-ctxCh
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__chan_big(), x}
	b := ctrl_2__chan_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
	close(ctxDone)
}

func ctrl_2__chan() {rt.P("fixture.go:473:6 ctrl_2__chan")
	ctxS := sourceString()
	ctxCh := make(chan string)
	ctxDone := make(chan struct{})
	go ctxChanSC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

type ctrl_2__wg_by []string

func (s ctrl_2__wg_by) Len() int {rt.P("fixture.go:484:24 ctrl_2__wg_by.Len")
	return len(s)
}

func (s ctrl_2__wg_by) Less(i, j int) bool {rt.P("fixture.go:488:24 ctrl_2__wg_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2__wg_by) Swap(i, j int) {rt.P("fixture.go:492:24 ctrl_2__wg_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2__wg_big() string {rt.P("fixture.go:496:6 ctrl_2__wg_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxWgSC(ctxSrc string, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:504:6 ctxWgSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__wg_big(), x}
	b := ctrl_2__wg_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
	ctxGroup.Done()
}

func ctrl_2__wg() {rt.P("fixture.go:516:6 ctrl_2__wg")
	ctxS := sourceString()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgSC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_sort_moved__go": flow_sort_moved__go,
	"flow_sort_moved__chan": flow_sort_moved__chan,
	"flow_sort_moved__wg": flow_sort_moved__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
	"flow_sort_moved_string__go": flow_sort_moved_string__go,
	"flow_sort_moved_string__chan": flow_sort_moved_string__chan,
	"flow_sort_moved_string__wg": flow_sort_moved_string__wg,
	"ctrl_2__go": ctrl_2__go,
	"ctrl_2__chan": ctrl_2__chan,
	"ctrl_2__wg": ctrl_2__wg,
}
