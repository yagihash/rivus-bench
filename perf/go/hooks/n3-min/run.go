package main

func run_int() {
	drive()
}

func run_string() {
	s_drive()
}

var lanes = []lane{
	{"int", 5, run_int},
	{"string", 5, run_string},
}
