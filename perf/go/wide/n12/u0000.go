package main

func u0() {
	w := set_0(new_wide(), source(0))
	w = hop0(w)
	sink(0, get_0(w))
	sink(1, get_1(w))
}

func s_u0() {
	w := s_set_0(s_new_wide(), sourceString(0))
	w = s_hop0(w)
	sinkString(0, s_get_0(w))
	sinkString(1, s_get_1(w))
}

func u1() {
	w := set_1(new_wide(), source(1))
	w = hop0(w)
	sink(2, get_1(w))
	sink(3, get_2(w))
}

func s_u1() {
	w := s_set_1(s_new_wide(), sourceString(1))
	w = s_hop0(w)
	sinkString(2, s_get_1(w))
	sinkString(3, s_get_2(w))
}

func u2() {
	w := set_2(new_wide(), source(2))
	w = hop0(w)
	sink(4, get_2(w))
	sink(5, get_3(w))
}

func s_u2() {
	w := s_set_2(s_new_wide(), sourceString(2))
	w = s_hop0(w)
	sinkString(4, s_get_2(w))
	sinkString(5, s_get_3(w))
}

func u3() {
	w := set_3(new_wide(), source(3))
	w = hop0(w)
	sink(6, get_3(w))
	sink(7, get_4(w))
}

func s_u3() {
	w := s_set_3(s_new_wide(), sourceString(3))
	w = s_hop0(w)
	sinkString(6, s_get_3(w))
	sinkString(7, s_get_4(w))
}

func u4() {
	w := set_4(new_wide(), source(4))
	w = hop0(w)
	sink(8, get_4(w))
	sink(9, get_5(w))
}

func s_u4() {
	w := s_set_4(s_new_wide(), sourceString(4))
	w = s_hop0(w)
	sinkString(8, s_get_4(w))
	sinkString(9, s_get_5(w))
}
