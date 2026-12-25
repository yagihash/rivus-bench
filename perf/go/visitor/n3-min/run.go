package main

func run_int() {
	drive()
}

func run_string() {
	s_drive()
}

var lanes = []lane{
	{"int", 4, run_int},
	{"string", 4, run_string},
}
