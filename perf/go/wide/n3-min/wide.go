package main

type W0 struct {
	a0 int
	a1 int
}

func new_wide() *W0 {
	return &W0{}
}

func set_0(w *W0, v int) *W0 {
	w.a0 = v
	return w
}

func get_0(w *W0) int { return w.a0 }

func set_1(w *W0, v int) *W0 {
	w.a1 = v
	return w
}

func get_1(w *W0) int { return w.a1 }

func hop0(w *W0) *W0 { return w }

type s_W0 struct {
	a0 string
	a1 string
}

func s_new_wide() *s_W0 {
	return &s_W0{}
}

func s_set_0(w *s_W0, v string) *s_W0 {
	w.a0 = v
	return w
}

func s_get_0(w *s_W0) string { return w.a0 }

func s_set_1(w *s_W0, v string) *s_W0 {
	w.a1 = v
	return w
}

func s_get_1(w *s_W0) string { return w.a1 }

func s_hop0(w *s_W0) *s_W0 { return w }
