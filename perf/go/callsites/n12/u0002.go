package main

func u10() {
	sink(10, id(source(10)))
}

func s_u10() {
	sinkString(10, s_id(sourceString(10)))
}

func u11() {
	sink(11, id(source(11)))
}

func s_u11() {
	sinkString(11, s_id(sourceString(11)))
}
