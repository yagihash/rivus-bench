package main

func run_int() {
	u0()
	u1()
}

func run_string() {
	s_u0()
	s_u1()
}

var lanes = []lane{
	{"int", 2, run_int},
	{"string", 2, run_string},
}
