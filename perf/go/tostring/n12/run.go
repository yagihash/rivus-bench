package main

func run_int() {
	drive()
}

func run_string() {
	s_drive()
}

var lanes = []lane{
	{"int", 12, run_int},
	{"string", 12, run_string},
}
