package main

type Formula10 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula10) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula10) Refresh() {
	f.Set(f.left.Value())
}

func column10() {
	base := newItem(0)
	step0 := &Formula10{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(newWatch(step0, func(v int) { sink(10, v) }))
	base.Set(source(10))
}

type s_Formula10 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula10) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula10) Refresh() {
	f.Set(f.left.Value())
}

func s_column10() {
	base := s_newItem("")
	step0 := &s_Formula10{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(s_newWatch(step0, func(v string) { sinkString(10, v) }))
	base.Set(sourceString(10))
}

type Formula11 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula11) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula11) Refresh() {
	f.Set(f.left.Value())
}

func column11() {
	base := newItem(0)
	step0 := &Formula11{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(newWatch(step0, func(v int) { sink(11, v) }))
	base.Set(source(11))
}

type s_Formula11 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula11) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula11) Refresh() {
	f.Set(f.left.Value())
}

func s_column11() {
	base := s_newItem("")
	step0 := &s_Formula11{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(s_newWatch(step0, func(v string) { sinkString(11, v) }))
	base.Set(sourceString(11))
}
