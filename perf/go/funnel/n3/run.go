package main

func run_int() {
	site0()
	site1()
	site2()
}

func run_string() {
	s_site0()
	s_site1()
	s_site2()
}

var lanes = []lane{
	{"int", 3, run_int},
	{"string", 3, run_string},
}
