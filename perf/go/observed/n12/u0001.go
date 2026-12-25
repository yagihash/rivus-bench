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

type Formula6 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula6) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula6) Refresh() {
	f.Set(f.left.Value())
}

func column6() {
	base := newItem(0)
	step0 := &Formula6{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(newWatch(step0, func(v int) { sink(6, v) }))
	base.Set(source(6))
}

type s_Formula6 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula6) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula6) Refresh() {
	f.Set(f.left.Value())
}

func s_column6() {
	base := s_newItem("")
	step0 := &s_Formula6{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(s_newWatch(step0, func(v string) { sinkString(6, v) }))
	base.Set(sourceString(6))
}

type Formula7 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula7) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula7) Refresh() {
	f.Set(f.left.Value())
}

func column7() {
	base := newItem(0)
	step0 := &Formula7{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(newWatch(step0, func(v int) { sink(7, v) }))
	base.Set(source(7))
}

type s_Formula7 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula7) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula7) Refresh() {
	f.Set(f.left.Value())
}

func s_column7() {
	base := s_newItem("")
	step0 := &s_Formula7{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(s_newWatch(step0, func(v string) { sinkString(7, v) }))
	base.Set(sourceString(7))
}

type Formula8 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula8) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula8) Refresh() {
	f.Set(f.left.Value())
}

func column8() {
	base := newItem(0)
	step0 := &Formula8{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(newWatch(step0, func(v int) { sink(8, v) }))
	base.Set(source(8))
}

type s_Formula8 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula8) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula8) Refresh() {
	f.Set(f.left.Value())
}

func s_column8() {
	base := s_newItem("")
	step0 := &s_Formula8{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(s_newWatch(step0, func(v string) { sinkString(8, v) }))
	base.Set(sourceString(8))
}

type Formula9 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula9) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula9) Refresh() {
	f.Set(f.left.Value())
}

func column9() {
	base := newItem(0)
	step0 := &Formula9{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(newWatch(step0, func(v int) { sink(9, v) }))
	base.Set(source(9))
}

type s_Formula9 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula9) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula9) Refresh() {
	f.Set(f.left.Value())
}

func s_column9() {
	base := s_newItem("")
	step0 := &s_Formula9{left: base}
	step0.self = step0
	base.Follow(step0)
	step0.Follow(s_newWatch(step0, func(v string) { sinkString(9, v) }))
	base.Set(sourceString(9))
}
