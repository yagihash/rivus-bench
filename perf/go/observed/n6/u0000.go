package main

type Formula0 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula0) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula0) Refresh() {
	f.Set(f.left.Value())
}

func column0() {
	base := newItem(0)
	step0 := &Formula0{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(newWatch(step0, func(v int) { sink(0, v) }))
	base.Set(source(0))
}

type s_Formula0 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula0) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula0) Refresh() {
	f.Set(f.left.Value())
}

func s_column0() {
	base := s_newItem("")
	step0 := &s_Formula0{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(s_newWatch(step0, func(v string) { sinkString(0, v) }))
	base.Set(sourceString(0))
}

type Formula1 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula1) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula1) Refresh() {
	f.Set(f.left.Value())
}

func column1() {
	base := newItem(0)
	step0 := &Formula1{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(newWatch(step0, func(v int) { sink(1, v) }))
	base.Set(source(1))
}

type s_Formula1 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula1) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula1) Refresh() {
	f.Set(f.left.Value())
}

func s_column1() {
	base := s_newItem("")
	step0 := &s_Formula1{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(s_newWatch(step0, func(v string) { sinkString(1, v) }))
	base.Set(sourceString(1))
}

type Formula2 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula2) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula2) Refresh() {
	f.Set(f.left.Value())
}

func column2() {
	base := newItem(0)
	step0 := &Formula2{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(newWatch(step0, func(v int) { sink(2, v) }))
	base.Set(source(2))
}

type s_Formula2 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula2) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula2) Refresh() {
	f.Set(f.left.Value())
}

func s_column2() {
	base := s_newItem("")
	step0 := &s_Formula2{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(s_newWatch(step0, func(v string) { sinkString(2, v) }))
	base.Set(sourceString(2))
}

type Formula3 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula3) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula3) Refresh() {
	f.Set(f.left.Value())
}

func column3() {
	base := newItem(0)
	step0 := &Formula3{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(newWatch(step0, func(v int) { sink(3, v) }))
	base.Set(source(3))
}

type s_Formula3 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula3) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula3) Refresh() {
	f.Set(f.left.Value())
}

func s_column3() {
	base := s_newItem("")
	step0 := &s_Formula3{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(s_newWatch(step0, func(v string) { sinkString(3, v) }))
	base.Set(sourceString(3))
}

type Formula4 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula4) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula4) Refresh() {
	f.Set(f.left.Value())
}

func column4() {
	base := newItem(0)
	step0 := &Formula4{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(newWatch(step0, func(v int) { sink(4, v) }))
	base.Set(source(4))
}

type s_Formula4 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula4) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula4) Refresh() {
	f.Set(f.left.Value())
}

func s_column4() {
	base := s_newItem("")
	step0 := &s_Formula4{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(s_newWatch(step0, func(v string) { sinkString(4, v) }))
	base.Set(sourceString(4))
}
