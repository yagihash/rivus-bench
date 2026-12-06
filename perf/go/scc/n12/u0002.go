package main

func r10(x, y int, n int) int {
	sink(10, x)
	if n > 0 {
		return r11(x, y, n-1)
	}
	return x
}

func s_r10(x, y string, n int) string {
	sinkString(10, x)
	if n > 0 {
		return s_r11(x, y, n-1)
	}
	return x
}

func r11(x, y int, n int) int {
	sink(11, x)
	if n > 0 {
		return r0(x, y, n-1)
	}
	return x
}

func s_r11(x, y string, n int) string {
	sinkString(11, x)
	if n > 0 {
		return s_r0(x, y, n-1)
	}
	return x
}
