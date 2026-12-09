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

func ctxGoI(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:16:6 ctxGoI")
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:21:22 func-lit")
		return j >= k
	})
	sink(i)
	close(ctxDone)
}

func flow_search_predicate__go() {rt.P("fixture.go:28:6 flow_search_predicate__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoI(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanI(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:35:6 ctxChanI")
	ctxSrc := <-ctxCh
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:41:22 func-lit")
		return j >= k
	})
	sink(i)
	close(ctxDone)
}

func flow_search_predicate__chan() {rt.P("fixture.go:48:6 flow_search_predicate__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanI(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgI(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:57:6 ctxWgI")
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:62:22 func-lit")
		return j >= k
	})
	sink(i)
	ctxGroup.Done()
}

func flow_search_predicate__wg() {rt.P("fixture.go:69:6 flow_search_predicate__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgI(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

func ctxGoC(ctxSrc int, ctxDone chan struct{}) {rt.P("fixture.go:77:6 ctxGoC")
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:82:22 func-lit")
		return j >= k
	})
	sink(i)
	close(ctxDone)
}

func ctrl_1__go() {rt.P("fixture.go:89:6 ctrl_1__go")
	ctxS := source()
	ctxDone := make(chan struct{})
	go ctxGoC(ctxS, ctxDone)
	<-ctxDone
}

func ctxChanC(ctxCh chan int, ctxDone chan struct{}) {rt.P("fixture.go:96:6 ctxChanC")
	ctxSrc := <-ctxCh
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:102:22 func-lit")
		return j >= k
	})
	sink(i)
	close(ctxDone)
}

func ctrl_1__chan() {rt.P("fixture.go:109:6 ctrl_1__chan")
	ctxS := source()
	ctxCh := make(chan int)
	ctxDone := make(chan struct{})
	go ctxChanC(ctxCh, ctxDone)
	ctxCh <- ctxS
	<-ctxDone
}

func ctxWgC(ctxSrc int, ctxGroup *sync.WaitGroup) {rt.P("fixture.go:118:6 ctxWgC")
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:123:22 func-lit")
		return j >= k
	})
	sink(i)
	ctxGroup.Done()
}

func ctrl_1__wg() {rt.P("fixture.go:130:6 ctrl_1__wg")
	ctxS := source()
	var ctxGroup sync.WaitGroup
	ctxGroup.Add(1)
	go ctxWgC(ctxS, &ctxGroup)
	ctxGroup.Wait()
}

var flowVariants = map[string]func(){
	"flow_search_predicate__go": flow_search_predicate__go,
	"flow_search_predicate__chan": flow_search_predicate__chan,
	"flow_search_predicate__wg": flow_search_predicate__wg,
	"ctrl_1__go": ctrl_1__go,
	"ctrl_1__chan": ctrl_1__chan,
	"ctrl_1__wg": ctrl_1__wg,
}
