package main

func run_int() {
	read(build())
}

func run_string() {
	s_read(s_build())
}

var lanes = []lane{
	{"int", 4, run_int},
	{"string", 4, run_string},
}
