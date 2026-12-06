package main

func id(x int) int { return x }

func s_id(x string) string { return x }

func run_int() {
	u0()
	u1()
	u2()
}

func run_string() {
	s_u0()
	s_u1()
	s_u2()
}

var lanes = []lane{
	{"int", 3, run_int},
	{"string", 3, run_string},
}
