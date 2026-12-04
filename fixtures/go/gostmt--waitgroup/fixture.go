package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"sync"
)


func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	var wg sync.WaitGroup
	wg.Add(1)
	rt.G(13); go worker(&wg)
	wg.Wait()
	rt.T(2)
}

func worker(wg *sync.WaitGroup) {rt.P("fixture.go:18:6 worker")
	rt.T(5)
	if rt.D() {
		rt.T(6)
	}
	wg.Done()
}
