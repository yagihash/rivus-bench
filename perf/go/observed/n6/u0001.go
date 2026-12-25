package main

type Formula5 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula5) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula5) Refresh() {
	f.Set(f.left.Value())
}

func column5() {
	base := newItem(0)
	step0 := &Formula5{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(newWatch(step0, func(v int) { sink(5, v) }))
	base.Set(source(5))
}

type s_Formula5 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula5) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula5) Refresh() {
	f.Set(f.left.Value())
}

func s_column5() {
	base := s_newItem("")
	step0 := &s_Formula5{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(s_newWatch(step0, func(v string) { sinkString(5, v) }))
	base.Set(sourceString(5))
}
