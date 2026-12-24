package main

func run_int() {
	cfg := newConfig()
	u0(cfg)
	u1(cfg)
	u2(cfg)
}

func run_string() {
	cfg := s_newConfig()
	s_u0(cfg)
	s_u1(cfg)
	s_u2(cfg)
}

var lanes = []lane{
	{"int", 4, run_int},
	{"string", 4, run_string},
}
