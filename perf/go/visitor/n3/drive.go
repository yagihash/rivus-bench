package main

func build0(vs []Visitor) {
	vs[0] = &V0{}
	vs[1] = &V1{}
	vs[2] = &V2{}
}

func buildAll(vs []Visitor) {
	build0(vs)
}

func drive() {
	vs := make([]Visitor, 3)
	buildAll(vs)
	root := new0()
	x := source(3)
	for _, v := range vs {
		x = root.Accept(v, x)
	}
	sink(3, x)
}

func s_build0(vs []s_Visitor) {
	vs[0] = &s_V0{}
	vs[1] = &s_V1{}
	vs[2] = &s_V2{}
}

func s_buildAll(vs []s_Visitor) {
	s_build0(vs)
}

func s_drive() {
	vs := make([]s_Visitor, 3)
	s_buildAll(vs)
	root := s_new0()
	x := sourceString(3)
	for _, v := range vs {
		x = root.Accept(v, x)
	}
	sinkString(3, x)
}
