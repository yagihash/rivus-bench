package main

func run_int() {
	read(build())
}

func run_string() {
	s_read(s_build())
}

var lanes = []lane{
	{"int", 13, run_int},
	{"string", 13, run_string},
}
