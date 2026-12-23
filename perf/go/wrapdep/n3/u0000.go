package main

import "wraplib"

func u0() {
	held := source(0)
	sink(0, wraplib.Wrap3(func() int { return held }))
	sink(1, wraplib.Wrap3(func() int { return 1 }))
}

func s_u0() {
	held := sourceString(0)
	sinkString(0, wraplib.SWrap3(func() string { return held }))
	sinkString(1, wraplib.SWrap3(func() string { return "a" }))
}
