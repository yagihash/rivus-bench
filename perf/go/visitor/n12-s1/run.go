package main

func run_int() {
	drive()
}

func run_string() {
	s_drive()
}

var lanes = []lane{
	{"int", 13, run_int},
	{"string", 13, run_string},
}
