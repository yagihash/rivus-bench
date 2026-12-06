package main

func r5(x, y int, n int) int {
	sink(5, x)
	if n > 0 {
		return r6(x, y, n-1)
	}
	return x
}

func s_r5(x, y string, n int) string {
	sinkString(5, x)
	if n > 0 {
		return s_r6(x, y, n-1)
	}
	return x
}

func r6(x, y int, n int) int {
	sink(6, x)
	if n > 0 {
		return r7(x, y, n-1)
	}
	return x
}

func s_r6(x, y string, n int) string {
	sinkString(6, x)
	if n > 0 {
		return s_r7(x, y, n-1)
	}
	return x
}

func r7(x, y int, n int) int {
	sink(7, x)
	if n > 0 {
		return r8(x, y, n-1)
	}
	return x
}

func s_r7(x, y string, n int) string {
	sinkString(7, x)
	if n > 0 {
		return s_r8(x, y, n-1)
	}
	return x
}

func r8(x, y int, n int) int {
	sink(8, x)
	if n > 0 {
		return r9(x, y, n-1)
	}
	return x
}

func s_r8(x, y string, n int) string {
	sinkString(8, x)
	if n > 0 {
		return s_r9(x, y, n-1)
	}
	return x
}

func r9(x, y int, n int) int {
	sink(9, x)
	if n > 0 {
		return r10(x, y, n-1)
	}
	return x
}

func s_r9(x, y string, n int) string {
	sinkString(9, x)
	if n > 0 {
		return s_r10(x, y, n-1)
	}
	return x
}
