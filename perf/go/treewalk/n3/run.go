package main

func run_int() {
	k0 := &K0{}
	k1 := &K1{}
	k2 := &K2{own: 12}
	parts := []Part{
		k0,
		k1,
		k2,
	}
	k0.link(parts)
	k1.link(parts)
	k2.link(parts)
	parts[0].Walk(0)
}

func run_string() {
	k0 := &s_K0{}
	k1 := &s_K1{}
	k2 := &s_K2{own: "12"}
	parts := []s_Part{
		k0,
		k1,
		k2,
	}
	k0.link(parts)
	k1.link(parts)
	k2.link(parts)
	parts[0].Walk("")
}

var lanes = []lane{
	{"int", 2, run_int},
	{"string", 2, run_string},
}
