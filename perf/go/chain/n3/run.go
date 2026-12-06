package main

func run_int() {
	c0(source(0), source(1))
}

func run_string() {
	s_c0(sourceString(0), sourceString(1))
}

var lanes = []lane{
	{"int", 2, run_int},
	{"string", 2, run_string},
}
