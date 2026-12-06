package main

func apply(f func(int) int, x int) int { return f(x) }

func s_apply(f func(string) string, x string) string { return f(x) }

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
