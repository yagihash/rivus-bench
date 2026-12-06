package main

func run_int() {
	sink(12, r0(source(0), source(1), 12))
}

func run_string() {
	sinkString(12, s_r0(sourceString(0), sourceString(1), 12))
}

var lanes = []lane{
	{"int", 2, run_int},
	{"string", 2, run_string},
}
