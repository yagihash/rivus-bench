package main

func stir0(h *Hub, x int) {
	h.fire(0, x)
}

func s_stir0(h *s_Hub, x string) {
	h.fire(0, x)
}
