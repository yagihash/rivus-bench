package main

type Formula0 struct {
	Item
	left  Getter
	right Getter
	ready bool
}

func (f *Formula0) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value() + f.right.Value())
	}
	return f.Item.Value()
}

func (f *Formula0) Refresh() {
	f.Set(f.left.Value() + f.right.Value())
}

func column0() {
	base := newItem(0)
	other := newItem(1)
	step0 := &Formula0{left: base, right: other}
	step0.self = step0
	base.Follow(step0)
	other.Follow(step0)
	step0.Follow(newWatch(step0, func(v int) { sink(0, v) }))
	base.Set(source(0))
}

type s_Formula0 struct {
	s_Item
	left  s_Getter
	right s_Getter
	ready bool
}

func (f *s_Formula0) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value() + f.right.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula0) Refresh() {
	f.Set(f.left.Value() + f.right.Value())
}

func s_column0() {
	base := s_newItem("")
	other := s_newItem("a")
	step0 := &s_Formula0{left: base, right: other}
	step0.self = step0
	base.Follow(step0)
	other.Follow(step0)
	step0.Follow(s_newWatch(step0, func(v string) { sinkString(0, v) }))
	base.Set(sourceString(0))
}

type Formula1 struct {
	Item
	left  Getter
	right Getter
	ready bool
}

func (f *Formula1) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value() + f.right.Value())
	}
	return f.Item.Value()
}

func (f *Formula1) Refresh() {
	f.Set(f.left.Value() + f.right.Value())
}

func column1() {
	base := newItem(0)
	other := newItem(1)
	step0 := &Formula1{left: base, right: other}
	step0.self = step0
	base.Follow(step0)
	other.Follow(step0)
	step0.Follow(newWatch(step0, func(v int) { sink(1, v) }))
	base.Set(source(1))
}

type s_Formula1 struct {
	s_Item
	left  s_Getter
	right s_Getter
	ready bool
}

func (f *s_Formula1) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value() + f.right.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula1) Refresh() {
	f.Set(f.left.Value() + f.right.Value())
}

func s_column1() {
	base := s_newItem("")
	other := s_newItem("a")
	step0 := &s_Formula1{left: base, right: other}
	step0.self = step0
	base.Follow(step0)
	other.Follow(step0)
	step0.Follow(s_newWatch(step0, func(v string) { sinkString(1, v) }))
	base.Set(sourceString(1))
}

type Formula2 struct {
	Item
	left  Getter
	right Getter
	ready bool
}

func (f *Formula2) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value() + f.right.Value())
	}
	return f.Item.Value()
}

func (f *Formula2) Refresh() {
	f.Set(f.left.Value() + f.right.Value())
}

func column2() {
	base := newItem(0)
	other := newItem(1)
	step0 := &Formula2{left: base, right: other}
	step0.self = step0
	base.Follow(step0)
	other.Follow(step0)
	step0.Follow(newWatch(step0, func(v int) { sink(2, v) }))
	base.Set(source(2))
}

type s_Formula2 struct {
	s_Item
	left  s_Getter
	right s_Getter
	ready bool
}

func (f *s_Formula2) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value() + f.right.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula2) Refresh() {
	f.Set(f.left.Value() + f.right.Value())
}

func s_column2() {
	base := s_newItem("")
	other := s_newItem("a")
	step0 := &s_Formula2{left: base, right: other}
	step0.self = step0
	base.Follow(step0)
	other.Follow(step0)
	step0.Follow(s_newWatch(step0, func(v string) { sinkString(2, v) }))
	base.Set(sourceString(2))
}
