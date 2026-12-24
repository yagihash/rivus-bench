package adapterlib

type Wrap9 struct {
	Next Driver
	Log  func(int)
	F0   int
	F1   int
	F2   int
	F3   int
	seen int
}

func (a *Wrap9) Transact(fn func(int)) {
	a.Next.Transact(func(v int) {
		acc := 0
		acc += a.F1
		acc += a.F2
		acc += a.F3
		a.seen = acc
		a.Log(a.F0)
		fn(v)
	})
}

type SWrap9 struct {
	Next SDriver
	Log  func(string)
	F0   string
	F1   string
	F2   string
	F3   string
	seen string
}

func (a *SWrap9) Transact(fn func(string)) {
	a.Next.Transact(func(v string) {
		acc := ""
		acc += a.F1
		acc += a.F2
		acc += a.F3
		a.seen = acc
		a.Log(a.F0)
		fn(v)
	})
}

type Wrap10 struct {
	Next Driver
	F0   int
	F1   int
	F2   int
	F3   int
	seen int
}

func (a *Wrap10) Transact(fn func(int)) {
	var later []func()
	a.Next.Transact(func(v int) {
		acc := 0
		acc += a.F1
		acc += a.F2
		acc += a.F3
		a.seen = acc
		later = append(later, func() { fn(v) })
	})
	for _, f := range later {
		f()
	}
}

type SWrap10 struct {
	Next SDriver
	F0   string
	F1   string
	F2   string
	F3   string
	seen string
}

func (a *SWrap10) Transact(fn func(string)) {
	var later []func()
	a.Next.Transact(func(v string) {
		acc := ""
		acc += a.F1
		acc += a.F2
		acc += a.F3
		a.seen = acc
		later = append(later, func() { fn(v) })
	})
	for _, f := range later {
		f()
	}
}
