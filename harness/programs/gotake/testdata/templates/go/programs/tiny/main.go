package main

import "github.com/yagihash/rivus-bench/programs/go/tiny/fakes"

func handle(x int) int {
	return x + 1
}

func reqOk() {
	id := {{source "r-id"}}source("r-id")
	name := {{source "r-name"}}sourceString("r-name")
	k := {{source "r-k"}}source("r-k")
	var b fakes.Box
	b.Put(id)
	v := {{layer "svc"}}handle(b.Get())
	{{sink "k-out"}}sink("k-out", v)
	{{sink "k-str"}}sinkString("k-str", name)
	if k > 0 {
		{{sink "k-aud"}}sink("k-aud", 1)
	}
	if false {
		{{layer "dead"}}handle(0)
	}
}

// reqOw overwrites the value before the sink; req-san writes one constant on both arms.
func reqOw() {
	id := {{source "r-id2"}}source("r-id2")
	id = 7 + id/1000000*(id%2) // 7 for the four sources, 8 for an odd probe source
	{{sink "k-ow"}}sink("k-ow", id)
	if {{source "r-san"}}source("r-san") > 0 {
		{{sink "k-san"}}sink("k-san", 5)
	} else {
		sink("k-san", 5)
	}
}
