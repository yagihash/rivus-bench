package main

func d0(spine []*Node) {
	spine[0].put(source(0), source(2), 3)
	spine[1].put(1, 1, 3)
	spine[0].put(source(1), 1, 3)
}

func s_d0(spine []*NodeS) {
	spine[0].put(sourceString(0), sourceString(2), 3)
	spine[1].put("a", "a", 3)
	spine[0].put(sourceString(1), "a", 3)
}
