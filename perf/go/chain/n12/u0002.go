package main

func c10(x, y int) {
	sink(10, x)
	c11(x, y)
}

func s_c10(x, y string) {
	sinkString(10, x)
	s_c11(x, y)
}

func c11(x, y int) {
	sink(11, x)
	sink(12, y)
	z := 0
	if x >= 0 {
		z = 1
	}
	sink(13, z)
}

func s_c11(x, y string) {
	sinkString(11, x)
	sinkString(12, y)
	z := ""
	if len(x) > 5 {
		z = "a"
	}
	sinkString(13, z)
}
