package main

func run_int() {
	sink(3, r0(source(0), source(1), 3))
}

func run_string() {
	sinkString(3, s_r0(sourceString(0), sourceString(1), 3))
}

var lanes = []lane{
	{"int", 2, run_int},
	{"string", 2, run_string},
}
