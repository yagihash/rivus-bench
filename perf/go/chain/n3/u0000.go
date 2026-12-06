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
	sink(3, y)
	z := 0
	if x >= 0 {
		z = 1
	}
	sink(4, z)
}

func s_c2(x, y string) {
	sinkString(2, x)
	sinkString(3, y)
	z := ""
	if len(x) > 5 {
		z = "a"
	}
	sinkString(4, z)
}
