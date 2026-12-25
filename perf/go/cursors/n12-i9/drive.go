package main

func drivePart0() {
	use0(&C0{data: []int{source(0), 1}, pos: -1})
	use1(&C1{rest: &Node1{val: source(1), next: &Node1{val: 1}}})
	use2(&C2{first: source(2), second: 1})
	use3(&C3{ring: []int{1, source(3)}, head: 1})
	use4(&C4{rev: []int{1, source(4)}, pos: 2})
	use5(&C5{back: []int{source(5), 1}})
	use6(&C6{even: []int{source(6)}, odd: []int{1}, pos: -1})
	use7(&C7{data: []int{1, source(7)}, order: []int{1, 0}, pos: -1})
	use8(&C8{chunks: [][]int{{source(8)}, {1}}, off: -1})
	use9(&C1{rest: &Node1{val: source(9), next: &Node1{val: 1}}})
	use10(&C2{first: source(10), second: 1})
	use11(&C3{ring: []int{1, source(11)}, head: 1})
}

func drive() {
	drivePart0()
}

func s_drivePart0() {
	s_use0(&s_C0{data: []string{sourceString(0), "a"}, pos: -1})
	s_use1(&s_C1{rest: &s_Node1{val: sourceString(1), next: &s_Node1{val: "a"}}})
	s_use2(&s_C2{first: sourceString(2), second: "a"})
	s_use3(&s_C3{ring: []string{"a", sourceString(3)}, head: 1})
	s_use4(&s_C4{rev: []string{"a", sourceString(4)}, pos: 2})
	s_use5(&s_C5{back: []string{sourceString(5), "a"}})
	s_use6(&s_C6{even: []string{sourceString(6)}, odd: []string{"a"}, pos: -1})
	s_use7(&s_C7{data: []string{"a", sourceString(7)}, order: []int{1, 0}, pos: -1})
	s_use8(&s_C8{chunks: [][]string{{sourceString(8)}, {"a"}}, off: -1})
	s_use9(&s_C1{rest: &s_Node1{val: sourceString(9), next: &s_Node1{val: "a"}}})
	s_use10(&s_C2{first: sourceString(10), second: "a"})
	s_use11(&s_C3{ring: []string{"a", sourceString(11)}, head: 1})
}

func s_drive() {
	s_drivePart0()
}
