package main

func run_int() {
	site0()
	site1()
	site2()
	site3()
	site4()
	site5()
	site6()
	site7()
	site8()
	site9()
	site10()
	site11()
}

func run_string() {
	s_site0()
	s_site1()
	s_site2()
	s_site3()
	s_site4()
	s_site5()
	s_site6()
	s_site7()
	s_site8()
	s_site9()
	s_site10()
	s_site11()
}

var lanes = []lane{
	{"int", 3, run_int},
	{"string", 3, run_string},
}
