package main

func drivePart0() {
	use0(&C0{data: []int{source(0), 1}, pos: -1})
	use1(&C1{rest: &Node1{val: source(1), next: &Node1{val: 1}}})
	use2(&C2{first: source(2), second: 1})
	use3(&C1{rest: &Node1{val: source(3), next: &Node1{val: 1}}})
	use4(&C2{first: source(4), second: 1})
	use5(&C0{data: []int{source(5), 1}, pos: -1})
	use6(&C2{first: source(6), second: 1})
	use7(&C0{data: []int{source(7), 1}, pos: -1})
	use8(&C1{rest: &Node1{val: source(8), next: &Node1{val: 1}}})
	use9(&C0{data: []int{source(9), 1}, pos: -1})
	use10(&C1{rest: &Node1{val: source(10), next: &Node1{val: 1}}})
	use11(&C2{first: source(11), second: 1})
}

func drive() {
	drivePart0()
}

func s_drivePart0() {
	s_use0(&s_C0{data: []string{sourceString(0), "a"}, pos: -1})
	s_use1(&s_C1{rest: &s_Node1{val: sourceString(1), next: &s_Node1{val: "a"}}})
	s_use2(&s_C2{first: sourceString(2), second: "a"})
	s_use3(&s_C1{rest: &s_Node1{val: sourceString(3), next: &s_Node1{val: "a"}}})
	s_use4(&s_C2{first: sourceString(4), second: "a"})
	s_use5(&s_C0{data: []string{sourceString(5), "a"}, pos: -1})
	s_use6(&s_C2{first: sourceString(6), second: "a"})
	s_use7(&s_C0{data: []string{sourceString(7), "a"}, pos: -1})
	s_use8(&s_C1{rest: &s_Node1{val: sourceString(8), next: &s_Node1{val: "a"}}})
	s_use9(&s_C0{data: []string{sourceString(9), "a"}, pos: -1})
	s_use10(&s_C1{rest: &s_Node1{val: sourceString(10), next: &s_Node1{val: "a"}}})
	s_use11(&s_C2{first: sourceString(11), second: "a"})
}

func s_drive() {
	s_drivePart0()
}
