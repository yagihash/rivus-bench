package main

func run_int() {
	spine := build(5)
	d0(spine)
	readout(spine[0])
}

func run_string() {
	spine := s_build(5)
	s_d0(spine)
	s_readout(spine[0])
}

var lanes = []lane{
	{"int", 3, run_int},
	{"string", 3, run_string},
}
