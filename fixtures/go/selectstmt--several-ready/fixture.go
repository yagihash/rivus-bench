package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// Two cases are ready (a and b hold a value), the third is not (c is empty and nobody sends):
// the language takes one of the ready ones, any of them, by chance. The case bodies record the
// choice with rt.Chose (1 for a, 2 for b, 3 for c), not with a mark, so the function's marks are
// the same in every run; the row's ready set is [1, 2] and the run check fails on a 3.
func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	a := make(chan int, 1)
	b := make(chan int, 1)
	c := make(chan int)
	a <- 1
	b <- 2
	select {
	case <-a:
		rt.Chose(1)
	case <-b:
		rt.Chose(2)
	case <-c:
		rt.Chose(3)
	}
	rt.T(9)
}
