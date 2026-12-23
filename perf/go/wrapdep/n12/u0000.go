package main

import "wraplib"

func u0() {
	held := source(0)
	sink(0, wraplib.Wrap12(func() int { return held }))
	sink(1, wraplib.Wrap12(func() int { return 1 }))
}

func s_u0() {
	held := sourceString(0)
	sinkString(0, wraplib.SWrap12(func() string { return held }))
	sinkString(1, wraplib.SWrap12(func() string { return "a" }))
}
