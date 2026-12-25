package main

func run_int() {
	drive()
}

func run_string() {
	s_drive()
}

var lanes = []lane{
	{"int", 3, run_int},
	{"string", 3, run_string},
}
