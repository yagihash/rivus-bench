package main

func u0() {
	k := source(0)
	f := func(x int) int { return x + k }
	sink(0, apply(f, 1))
}

func s_u0() {
	k := sourceString(0)
	f := func(x string) string { return x + k }
	sinkString(0, s_apply(f, "a"))
}

func u1() {
	k := source(1)
	f := func(x int) int { return x + k }
	sink(1, apply(f, 1))
}

func s_u1() {
	k := sourceString(1)
	f := func(x string) string { return x + k }
	sinkString(1, s_apply(f, "a"))
}

func u2() {
	k := source(2)
	f := func(x int) int { return x + k }
	sink(2, apply(f, 1))
}

func s_u2() {
	k := sourceString(2)
	f := func(x string) string { return x + k }
	sinkString(2, s_apply(f, "a"))
}

func u3() {
	k := source(3)
	f := func(x int) int { return x + k }
	sink(3, apply(f, 1))
}

func s_u3() {
	k := sourceString(3)
	f := func(x string) string { return x + k }
	sinkString(3, s_apply(f, "a"))
}

func u4() {
	k := source(4)
	f := func(x int) int { return x + k }
	sink(4, apply(f, 1))
}

func s_u4() {
	k := sourceString(4)
	f := func(x string) string { return x + k }
	sinkString(4, s_apply(f, "a"))
}
