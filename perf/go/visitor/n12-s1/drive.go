package main

func build0(vs []Visitor) {
	vs[0] = &V0{}
	vs[1] = &V1{}
	vs[2] = &V2{}
	vs[3] = &V3{}
	vs[4] = &V4{}
	vs[5] = &V5{}
	vs[6] = &V6{}
	vs[7] = &V7{}
	vs[8] = &V8{}
	vs[9] = &V9{}
	vs[10] = &V10{}
	vs[11] = &V11{}
}

func buildAll(vs []Visitor) {
	build0(vs)
}

func link0(vs []Visitor) {
	vs[0].(*V0).next = vs[1]
	vs[1].(*V1).next = vs[2]
	vs[2].(*V2).next = vs[3]
	vs[3].(*V3).next = vs[4]
	vs[4].(*V4).next = vs[5]
	vs[5].(*V5).next = vs[6]
	vs[6].(*V6).next = vs[7]
	vs[7].(*V7).next = vs[8]
	vs[8].(*V8).next = vs[9]
	vs[9].(*V9).next = vs[10]
	vs[10].(*V10).next = vs[11]
	vs[11].(*V11).next = vs[0]
}

func linkAll(vs []Visitor) {
	link0(vs)
}

func drive() {
	vs := make([]Visitor, 12)
	buildAll(vs)
	linkAll(vs)
	root := new0()
	for i := range 12 {
		root.Accept(vs[i-i%4], 1, -1)
	}
	x := source(12)
	for i := range 12 {
		x = root.Accept(vs[i-i%4], x, i)
	}
	sink(12, x)
}

func s_build0(vs []s_Visitor) {
	vs[0] = &s_V0{}
	vs[1] = &s_V1{}
	vs[2] = &s_V2{}
	vs[3] = &s_V3{}
	vs[4] = &s_V4{}
	vs[5] = &s_V5{}
	vs[6] = &s_V6{}
	vs[7] = &s_V7{}
	vs[8] = &s_V8{}
	vs[9] = &s_V9{}
	vs[10] = &s_V10{}
	vs[11] = &s_V11{}
}

func s_buildAll(vs []s_Visitor) {
	s_build0(vs)
}

func s_link0(vs []s_Visitor) {
	vs[0].(*s_V0).next = vs[1]
	vs[1].(*s_V1).next = vs[2]
	vs[2].(*s_V2).next = vs[3]
	vs[3].(*s_V3).next = vs[4]
	vs[4].(*s_V4).next = vs[5]
	vs[5].(*s_V5).next = vs[6]
	vs[6].(*s_V6).next = vs[7]
	vs[7].(*s_V7).next = vs[8]
	vs[8].(*s_V8).next = vs[9]
	vs[9].(*s_V9).next = vs[10]
	vs[10].(*s_V10).next = vs[11]
	vs[11].(*s_V11).next = vs[0]
}

func s_linkAll(vs []s_Visitor) {
	s_link0(vs)
}

func s_drive() {
	vs := make([]s_Visitor, 12)
	s_buildAll(vs)
	s_linkAll(vs)
	root := s_new0()
	for i := range 12 {
		root.Accept(vs[i-i%4], "a", -1)
	}
	x := sourceString(12)
	for i := range 12 {
		x = root.Accept(vs[i-i%4], x, i)
	}
	sinkString(12, x)
}
