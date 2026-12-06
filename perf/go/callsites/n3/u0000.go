package main

func u0() {
	sink(0, id(source(0)))
}

func s_u0() {
	sinkString(0, s_id(sourceString(0)))
}

func u1() {
	sink(1, id(source(1)))
}

func s_u1() {
	sinkString(1, s_id(sourceString(1)))
}

func u2() {
	sink(2, id(source(2)))
}

func s_u2() {
	sinkString(2, s_id(sourceString(2)))
}
