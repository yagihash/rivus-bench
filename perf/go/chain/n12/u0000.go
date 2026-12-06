package main

func c0(x, y int) {
	sink(0, x)
	c1(x, y)
}

func s_c0(x, y string) {
	sinkString(0, x)
	s_c1(x, y)
}

func c1(x, y int) {
	sink(1, x)
	c2(x, y)
}

func s_c1(x, y string) {
	sinkString(1, x)
	s_c2(x, y)
}

func c2(x, y int) {
	sink(2, x)
	c3(x, y)
}

func s_c2(x, y string) {
	sinkString(2, x)
	s_c3(x, y)
}

func c3(x, y int) {
	sink(3, x)
	c4(x, y)
}

func s_c3(x, y string) {
	sinkString(3, x)
	s_c4(x, y)
}

func c4(x, y int) {
	sink(4, x)
	c5(x, y)
}

func s_c4(x, y string) {
	sinkString(4, x)
	s_c5(x, y)
}
