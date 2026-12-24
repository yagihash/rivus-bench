package main

func run_int() {
	u0()
}

func run_string() {
	s_u0()
}

var lanes = []lane{
	{"int", 3, run_int},
	{"string", 3, run_string},
}
