package main

func r0(x, y int, n int) int {
	sink(0, x)
	if n > 0 {
		return r1(x, y, n-1)
	}
	return x
}

func s_r0(x, y string, n int) string {
	sinkString(0, x)
	if n > 0 {
		return s_r1(x, y, n-1)
	}
	return x
}

func r1(x, y int, n int) int {
	sink(1, x)
	if n > 0 {
		return r2(x, y, n-1)
	}
	return x
}

func s_r1(x, y string, n int) string {
	sinkString(1, x)
	if n > 0 {
		return s_r2(x, y, n-1)
	}
	return x
}

func r2(x, y int, n int) int {
	sink(2, x)
	if n > 0 {
		return r3(x, y, n-1)
	}
	return x
}

func s_r2(x, y string, n int) string {
	sinkString(2, x)
	if n > 0 {
		return s_r3(x, y, n-1)
	}
	return x
}

func r3(x, y int, n int) int {
	sink(3, x)
	if n > 0 {
		return r4(x, y, n-1)
	}
	return x
}

func s_r3(x, y string, n int) string {
	sinkString(3, x)
	if n > 0 {
		return s_r4(x, y, n-1)
	}
	return x
}

func r4(x, y int, n int) int {
	sink(4, x)
	if n > 0 {
		return r5(x, y, n-1)
	}
	return x
}

func s_r4(x, y string, n int) string {
	sinkString(4, x)
	if n > 0 {
		return s_r5(x, y, n-1)
	}
	return x
}
