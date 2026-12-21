package main

import "biglib"

func u0() {
	sink(0, biglib.Pass0(source(0)))
}

func s_u0() {
	sinkString(0, biglib.SPass0(sourceString(0)))
}

func u1() {
	sink(1, biglib.Store1(source(1)))
}

func s_u1() {
	sinkString(1, biglib.SStore1(sourceString(1)))
}
