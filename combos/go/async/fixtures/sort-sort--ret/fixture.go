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

func ctxGoE(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:38:6 ctxGoE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__go_big(), x}
	b := flow_sort_moved__go_by(s)
	sort.Sort(b)
	r := s[0]
	ctxRes <- r
}

func flow_sort_moved__go() {rt.P("fixture.go:49:6 flow_sort_moved__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoE(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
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

func ctxChanE(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:79:6 ctxChanE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__chan_big(), x}
	b := flow_sort_moved__chan_by(s)
	sort.Sort(b)
	r := s[0]
	ctxCh <- r
}

func flow_sort_moved__chan() {rt.P("fixture.go:90:6 flow_sort_moved__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanE(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type flow_sort_moved__wg_by []int

func (s flow_sort_moved__wg_by) Len() int {rt.P("fixture.go:100:33 flow_sort_moved__wg_by.Len")
	return len(s)
}

func (s flow_sort_moved__wg_by) Less(i, j int) bool {rt.P("fixture.go:104:33 flow_sort_moved__wg_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__wg_by) Swap(i, j int) {rt.P("fixture.go:108:33 flow_sort_moved__wg_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__wg_big() int {rt.P("fixture.go:112:6 flow_sort_moved__wg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxWgE(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:120:6 ctxWgE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__wg_big(), x}
	b := flow_sort_moved__wg_by(s)
	sort.Sort(b)
	r := s[0]
	*ctxOut = r
	ctxGroup.Done()
}

func flow_sort_moved__wg() {rt.P("fixture.go:132:6 flow_sort_moved__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgE(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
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

func ctxGoC(ctxSrc int, ctxRes chan int) {rt.P("fixture.go:165:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__go_big(), x}
	b := ctrl_1__go_by(s)
	sort.Sort(b)
	r := s[0]
	ctxRes <- r
}

func ctrl_1__go() {rt.P("fixture.go:176:6 ctrl_1__go")
	ctxS := source()
	ctxRes := make(chan int, 1)
	go ctxGoC(ctxS, ctxRes)
	ctxR := <-ctxRes
	sink(ctxR)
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

func ctxChanC(ctxSrc int, ctxCh chan int) {rt.P("fixture.go:206:6 ctxChanC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__chan_big(), x}
	b := ctrl_1__chan_by(s)
	sort.Sort(b)
	r := s[0]
	ctxCh <- r
}

func ctrl_1__chan() {rt.P("fixture.go:217:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	go ctxChanC(ctxS, ctxCh)
	ctxR := <-ctxCh
	sink(ctxR)
}

type ctrl_1__wg_by []int

func (s ctrl_1__wg_by) Len() int {rt.P("fixture.go:227:24 ctrl_1__wg_by.Len")
	return len(s)
}

func (s ctrl_1__wg_by) Less(i, j int) bool {rt.P("fixture.go:231:24 ctrl_1__wg_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__wg_by) Swap(i, j int) {rt.P("fixture.go:235:24 ctrl_1__wg_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__wg_big() int {rt.P("fixture.go:239:6 ctrl_1__wg_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxWgC(ctxSrc int, ctxOut *int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:247:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__wg_big(), x}
	b := ctrl_1__wg_by(s)
	sort.Sort(b)
	r := s[0]
	*ctxOut = r
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:259:6 ctrl_1__wg")
	ctxS := source()
	var ctxVal int
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxVal, &ctxGroup)
	ctxGroup.Wait()
	ctxR := ctxVal
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_sort_moved__go": flow_sort_moved__go,
	"flow_sort_moved__chan": flow_sort_moved__chan,
	"flow_sort_moved__wg": flow_sort_moved__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
