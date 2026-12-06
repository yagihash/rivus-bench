package main

func u10() {
	k := source(10)
	f := func(x int) int { return x + k }
	sink(10, apply(f, 1))
}

func s_u10() {
	k := sourceString(10)
	f := func(x string) string { return x + k }
	sinkString(10, s_apply(f, "a"))
}

func u11() {
	k := source(11)
	f := func(x int) int { return x + k }
	sink(11, apply(f, 1))
}

func s_u11() {
	k := sourceString(11)
	f := func(x string) string { return x + k }
	sinkString(11, s_apply(f, "a"))
}
