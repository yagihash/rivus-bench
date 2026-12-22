package main

func load0(vals []int) {
	vals[0] = source(0)
	vals[1] = source(1)
	vals[2] = source(2)
}

func build0(h *Hub, objs []any) {
	o0 := &Obj0{next: &Obj0{next: &Obj0{next: &Obj0{}}}}
	objs[0] = o0
	hook0(h, o0)
	o1 := &Obj1{next: &Obj1{next: &Obj1{next: &Obj1{}}}}
	objs[1] = o1
	hook1(h, o1)
	o2 := &Obj2{next: &Obj2{next: &Obj2{next: &Obj2{}}}}
	objs[2] = o2
	hook2(h, o2)
}

func check0(objs []any) {
	o0 := objs[0].(*Obj0)
	sink(0, o0.next.next.next.val)
	sink(3, o0.next.next.next.spare)
	o1 := objs[1].(*Obj1)
	sink(1, o1.next.next.next.val)
	sink(4, o1.next.next.next.spare)
	o2 := objs[2].(*Obj2)
	sink(2, o2.next.next.next.val)
	sink(5, o2.next.next.next.spare)
}

func s_load0(vals []string) {
	vals[0] = sourceString(0)
	vals[1] = sourceString(1)
	vals[2] = sourceString(2)
}

func s_build0(h *s_Hub, objs []any) {
	o0 := &s_Obj0{next: &s_Obj0{next: &s_Obj0{next: &s_Obj0{}}}}
	objs[0] = o0
	s_hook0(h, o0)
	o1 := &s_Obj1{next: &s_Obj1{next: &s_Obj1{next: &s_Obj1{}}}}
	objs[1] = o1
	s_hook1(h, o1)
	o2 := &s_Obj2{next: &s_Obj2{next: &s_Obj2{next: &s_Obj2{}}}}
	objs[2] = o2
	s_hook2(h, o2)
}

func s_check0(objs []any) {
	o0 := objs[0].(*s_Obj0)
	sinkString(0, o0.next.next.next.val)
	sinkString(3, o0.next.next.next.spare)
	o1 := objs[1].(*s_Obj1)
	sinkString(1, o1.next.next.next.val)
	sinkString(4, o1.next.next.next.spare)
	o2 := objs[2].(*s_Obj2)
	sinkString(2, o2.next.next.next.val)
	sinkString(5, o2.next.next.next.spare)
}
