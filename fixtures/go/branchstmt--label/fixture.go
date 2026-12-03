package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

func fixture() {rt.P("fixture.go:5:6 fixture")
	rt.T(1)
outer:
	for i := 0; i < 2; i++ {
		rt.T(2)
		for j := 0; j < 2; j++ {
			rt.T(3)
			if rt.D() {
				if j == 0 {
					continue outer
				}
				break outer
			}
			rt.T(4)
		}
		rt.T(5)
	sw:
		switch {
		case rt.D():
			rt.T(6)
			if i == 0 {
				break sw
			}
			rt.T(7)
		}
		rt.T(8)
	}
	rt.T(9)
}
