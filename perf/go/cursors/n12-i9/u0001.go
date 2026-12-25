package main

func use5(c Cursor) {
	acc := 0
	for c.Next() {
		acc += c.Value()
	}
	sink(5, acc)
}

func s_use5(c s_Cursor) {
	acc := ""
	for c.Next() {
		acc += c.Value()
	}
	sinkString(5, acc)
}

func use6(c Cursor) {
	c.Next()
	sink(6, c.Value())
}

func s_use6(c s_Cursor) {
	c.Next()
	sinkString(6, c.Value())
}

func use7(c Cursor) {
	c.Next()
	c.Next()
	sink(7, c.Value())
}

func s_use7(c s_Cursor) {
	c.Next()
	c.Next()
	sinkString(7, c.Value())
}

func use8(c Cursor) {
	acc := 0
	for c.Next() {
		acc += c.Value()
	}
	sink(8, acc)
}

func s_use8(c s_Cursor) {
	acc := ""
	for c.Next() {
		acc += c.Value()
	}
	sinkString(8, acc)
}

func use9(c Cursor) {
	c.Next()
	sink(9, c.Value())
}

func s_use9(c s_Cursor) {
	c.Next()
	sinkString(9, c.Value())
}
