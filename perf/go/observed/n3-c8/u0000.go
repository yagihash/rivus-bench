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

func column0() {
	base := newItem(0)
	step0 := &Formula0{left: base}
	step0.self = step0
	base.Follow(step0)
	step1 := &Formula1{left: step0}
	step1.self = step1
	step0.Follow(step1)
	step2 := &Formula2{left: step1}
	step2.self = step2
	step1.Follow(step2)
	step3 := &Formula3{left: step2}
	step3.self = step3
	step2.Follow(step3)
	step4 := &Formula4{left: step3}
	step4.self = step4
	step3.Follow(step4)
	step5 := &Formula5{left: step4}
	step5.self = step5
	step4.Follow(step5)
	step6 := &Formula6{left: step5}
	step6.self = step6
	step5.Follow(step6)
	step7 := &Formula7{left: step6}
	step7.self = step7
	step6.Follow(step7)
	step7.Follow(newWatch(step7, func(v int) { sink(0, v) }))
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

func s_column0() {
	base := s_newItem("")
	step0 := &s_Formula0{left: base}
	step0.self = step0
	base.Follow(step0)
	step1 := &s_Formula1{left: step0}
	step1.self = step1
	step0.Follow(step1)
	step2 := &s_Formula2{left: step1}
	step2.self = step2
	step1.Follow(step2)
	step3 := &s_Formula3{left: step2}
	step3.self = step3
	step2.Follow(step3)
	step4 := &s_Formula4{left: step3}
	step4.self = step4
	step3.Follow(step4)
	step5 := &s_Formula5{left: step4}
	step5.self = step5
	step4.Follow(step5)
	step6 := &s_Formula6{left: step5}
	step6.self = step6
	step5.Follow(step6)
	step7 := &s_Formula7{left: step6}
	step7.self = step7
	step6.Follow(step7)
	step7.Follow(s_newWatch(step7, func(v string) { sinkString(0, v) }))
	base.Set(sourceString(0))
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

type Formula12 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula12) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula12) Refresh() {
	f.Set(f.left.Value())
}

type Formula13 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula13) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula13) Refresh() {
	f.Set(f.left.Value())
}

type Formula14 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula14) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula14) Refresh() {
	f.Set(f.left.Value())
}

type Formula15 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula15) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula15) Refresh() {
	f.Set(f.left.Value())
}

func column1() {
	base := newItem(0)
	step0 := &Formula8{left: base}
	step0.self = step0
	base.Follow(step0)
	step1 := &Formula9{left: step0}
	step1.self = step1
	step0.Follow(step1)
	step2 := &Formula10{left: step1}
	step2.self = step2
	step1.Follow(step2)
	step3 := &Formula11{left: step2}
	step3.self = step3
	step2.Follow(step3)
	step4 := &Formula12{left: step3}
	step4.self = step4
	step3.Follow(step4)
	step5 := &Formula13{left: step4}
	step5.self = step5
	step4.Follow(step5)
	step6 := &Formula14{left: step5}
	step6.self = step6
	step5.Follow(step6)
	step7 := &Formula15{left: step6}
	step7.self = step7
	step6.Follow(step7)
	step7.Follow(newWatch(step7, func(v int) { sink(1, v) }))
	base.Set(source(1))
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

type s_Formula12 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula12) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula12) Refresh() {
	f.Set(f.left.Value())
}

type s_Formula13 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula13) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula13) Refresh() {
	f.Set(f.left.Value())
}

type s_Formula14 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula14) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula14) Refresh() {
	f.Set(f.left.Value())
}

type s_Formula15 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula15) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula15) Refresh() {
	f.Set(f.left.Value())
}

func s_column1() {
	base := s_newItem("")
	step0 := &s_Formula8{left: base}
	step0.self = step0
	base.Follow(step0)
	step1 := &s_Formula9{left: step0}
	step1.self = step1
	step0.Follow(step1)
	step2 := &s_Formula10{left: step1}
	step2.self = step2
	step1.Follow(step2)
	step3 := &s_Formula11{left: step2}
	step3.self = step3
	step2.Follow(step3)
	step4 := &s_Formula12{left: step3}
	step4.self = step4
	step3.Follow(step4)
	step5 := &s_Formula13{left: step4}
	step5.self = step5
	step4.Follow(step5)
	step6 := &s_Formula14{left: step5}
	step6.self = step6
	step5.Follow(step6)
	step7 := &s_Formula15{left: step6}
	step7.self = step7
	step6.Follow(step7)
	step7.Follow(s_newWatch(step7, func(v string) { sinkString(1, v) }))
	base.Set(sourceString(1))
}

type Formula16 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula16) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula16) Refresh() {
	f.Set(f.left.Value())
}

type Formula17 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula17) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula17) Refresh() {
	f.Set(f.left.Value())
}

type Formula18 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula18) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula18) Refresh() {
	f.Set(f.left.Value())
}

type Formula19 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula19) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula19) Refresh() {
	f.Set(f.left.Value())
}

type Formula20 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula20) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula20) Refresh() {
	f.Set(f.left.Value())
}

type Formula21 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula21) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula21) Refresh() {
	f.Set(f.left.Value())
}

type Formula22 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula22) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula22) Refresh() {
	f.Set(f.left.Value())
}

type Formula23 struct {
	Item
	left  Getter
	ready bool
}

func (f *Formula23) Value() int {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.Item.Value()
}

func (f *Formula23) Refresh() {
	f.Set(f.left.Value())
}

func column2() {
	base := newItem(0)
	step0 := &Formula16{left: base}
	step0.self = step0
	base.Follow(step0)
	step1 := &Formula17{left: step0}
	step1.self = step1
	step0.Follow(step1)
	step2 := &Formula18{left: step1}
	step2.self = step2
	step1.Follow(step2)
	step3 := &Formula19{left: step2}
	step3.self = step3
	step2.Follow(step3)
	step4 := &Formula20{left: step3}
	step4.self = step4
	step3.Follow(step4)
	step5 := &Formula21{left: step4}
	step5.self = step5
	step4.Follow(step5)
	step6 := &Formula22{left: step5}
	step6.self = step6
	step5.Follow(step6)
	step7 := &Formula23{left: step6}
	step7.self = step7
	step6.Follow(step7)
	step7.Follow(newWatch(step7, func(v int) { sink(2, v) }))
	base.Set(source(2))
}

type s_Formula16 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula16) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula16) Refresh() {
	f.Set(f.left.Value())
}

type s_Formula17 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula17) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula17) Refresh() {
	f.Set(f.left.Value())
}

type s_Formula18 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula18) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula18) Refresh() {
	f.Set(f.left.Value())
}

type s_Formula19 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula19) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula19) Refresh() {
	f.Set(f.left.Value())
}

type s_Formula20 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula20) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula20) Refresh() {
	f.Set(f.left.Value())
}

type s_Formula21 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula21) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula21) Refresh() {
	f.Set(f.left.Value())
}

type s_Formula22 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula22) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula22) Refresh() {
	f.Set(f.left.Value())
}

type s_Formula23 struct {
	s_Item
	left  s_Getter
	ready bool
}

func (f *s_Formula23) Value() string {
	if !f.ready {
		f.ready = true
		f.Set(f.left.Value())
	}
	return f.s_Item.Value()
}

func (f *s_Formula23) Refresh() {
	f.Set(f.left.Value())
}

func s_column2() {
	base := s_newItem("")
	step0 := &s_Formula16{left: base}
	step0.self = step0
	base.Follow(step0)
	step1 := &s_Formula17{left: step0}
	step1.self = step1
	step0.Follow(step1)
	step2 := &s_Formula18{left: step1}
	step2.self = step2
	step1.Follow(step2)
	step3 := &s_Formula19{left: step2}
	step3.self = step3
	step2.Follow(step3)
	step4 := &s_Formula20{left: step3}
	step4.self = step4
	step3.Follow(step4)
	step5 := &s_Formula21{left: step4}
	step5.self = step5
	step4.Follow(step5)
	step6 := &s_Formula22{left: step5}
	step6.self = step6
	step5.Follow(step6)
	step7 := &s_Formula23{left: step6}
	step7.self = step7
	step6.Follow(step7)
	step7.Follow(s_newWatch(step7, func(v string) { sinkString(2, v) }))
	base.Set(sourceString(2))
}
