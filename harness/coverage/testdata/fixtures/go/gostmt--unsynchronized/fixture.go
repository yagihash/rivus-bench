package main

import rt "x/rt"

func fixture() {
	rt.T(1)
	if rt.D() {
		rt.T(2)
	}
}
