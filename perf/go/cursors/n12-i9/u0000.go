package main

func use0(c Cursor) {
	c.Next()
	sink(0, c.Value())
}

func s_use0(c s_Cursor) {
	c.Next()
	sinkString(0, c.Value())
}

func use1(c Cursor) {
	c.Next()
	c.Next()
	sink(1, c.Value())
}

func s_use1(c s_Cursor) {
	c.Next()
	c.Next()
	sinkString(1, c.Value())
}

func use2(c Cursor) {
	acc := 0
	for c.Next() {
		acc += c.Value()
	}
	sink(2, acc)
}

func s_use2(c s_Cursor) {
	acc := ""
	for c.Next() {
		acc += c.Value()
	}
	sinkString(2, acc)
}

func use3(c Cursor) {
	c.Next()
	sink(3, c.Value())
}

func s_use3(c s_Cursor) {
	c.Next()
	sinkString(3, c.Value())
}

func use4(c Cursor) {
	c.Next()
	c.Next()
	sink(4, c.Value())
}

func s_use4(c s_Cursor) {
	c.Next()
	c.Next()
	sinkString(4, c.Value())
}
