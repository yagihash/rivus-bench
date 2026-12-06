package main

func c5(x, y int) {
	sink(5, x)
	c6(x, y)
}

func s_c5(x, y string) {
	sinkString(5, x)
	s_c6(x, y)
}

func c6(x, y int) {
	sink(6, x)
	c7(x, y)
}

func s_c6(x, y string) {
	sinkString(6, x)
	s_c7(x, y)
}

func c7(x, y int) {
	sink(7, x)
	c8(x, y)
}

func s_c7(x, y string) {
	sinkString(7, x)
	s_c8(x, y)
}

func c8(x, y int) {
	sink(8, x)
	c9(x, y)
}

func s_c8(x, y string) {
	sinkString(8, x)
	s_c9(x, y)
}

func c9(x, y int) {
	sink(9, x)
	c10(x, y)
}

func s_c9(x, y string) {
	sinkString(9, x)
	s_c10(x, y)
}
