package main

func use10(c Cursor) {
	c.Next()
	c.Next()
	sink(10, c.Value())
}

func s_use10(c s_Cursor) {
	c.Next()
	c.Next()
	sinkString(10, c.Value())
}

func use11(c Cursor) {
	acc := 0
	for c.Next() {
		acc += c.Value()
	}
	sink(11, acc)
}

func s_use11(c s_Cursor) {
	acc := ""
	for c.Next() {
		acc += c.Value()
	}
	sinkString(11, acc)
}
