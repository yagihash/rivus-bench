package main

func h0(r int) {
	sink(0, r)
}

func u0() {
	build0(h0)(source(0))
}

func s_h0(r string) {
	sinkString(0, r)
}

func s_u0() {
	s_build0(s_h0)(sourceString(0))
}

func h1(_ int) {
	sink(1, 1)
}

func u1() {
	build0(h1)(source(1))
}

func s_h1(_ string) {
	sinkString(1, "a")
}

func s_u1() {
	s_build0(s_h1)(sourceString(1))
}

func h2(r int) {
	sink(2, r)
}

func u2() {
	cbuild0(h2)(source(2))
}

func s_h2(r string) {
	sinkString(2, r)
}

func s_u2() {
	s_cbuild0(s_h2)(sourceString(2))
}
