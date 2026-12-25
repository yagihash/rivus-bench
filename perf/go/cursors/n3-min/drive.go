package main

func drivePart0() {
	use0(&C0{data: []int{source(0), 1}, pos: -1})
	use1(&C1{rest: &Node1{val: source(1), next: &Node1{val: 1}}})
	use2(&C2{first: source(2), second: 1})
}

func drive() {
	drivePart0()
}

func s_drivePart0() {
	s_use0(&s_C0{data: []string{sourceString(0), "a"}, pos: -1})
	s_use1(&s_C1{rest: &s_Node1{val: sourceString(1), next: &s_Node1{val: "a"}}})
	s_use2(&s_C2{first: sourceString(2), second: "a"})
}

func s_drive() {
	s_drivePart0()
}
