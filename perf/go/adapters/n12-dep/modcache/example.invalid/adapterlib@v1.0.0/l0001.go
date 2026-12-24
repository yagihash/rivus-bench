package adapterlib

type Wrap4 struct {
	Next Driver
	F0   int
	F1   int
	F2   int
	F3   int
	seen int
}

func (a *Wrap4) Transact(fn func(int)) {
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

type SWrap4 struct {
	Next SDriver
	F0   string
	F1   string
	F2   string
	F3   string
	seen string
}

func (a *SWrap4) Transact(fn func(string)) {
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

type Wrap5 struct {
	Next Driver
	F0   int
	F1   int
	F2   int
	F3   int
	seen int
}

func (a *Wrap5) Transact(fn func(int)) {
	closed := false
	a.Next.Transact(func(v int) {
		acc := 0
		acc += a.F1
		acc += a.F2
		acc += a.F3
		a.seen = acc
		if !closed {
			fn(v)
		}
	})
	closed = true
}

type SWrap5 struct {
	Next SDriver
	F0   string
	F1   string
	F2   string
	F3   string
	seen string
}

func (a *SWrap5) Transact(fn func(string)) {
	closed := false
	a.Next.Transact(func(v string) {
		acc := ""
		acc += a.F1
		acc += a.F2
		acc += a.F3
		a.seen = acc
		if !closed {
			fn(v)
		}
	})
	closed = true
}

type Wrap6 struct {
	Next Driver
	Log  func(int)
	F0   int
	F1   int
	F2   int
	F3   int
	seen int
}

func (a *Wrap6) Transact(fn func(int)) {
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

type SWrap6 struct {
	Next SDriver
	Log  func(string)
	F0   string
	F1   string
	F2   string
	F3   string
	seen string
}

func (a *SWrap6) Transact(fn func(string)) {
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

type Wrap7 struct {
	Next Driver
	F0   int
	F1   int
	F2   int
	F3   int
	seen int
}

func (a *Wrap7) Transact(fn func(int)) {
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

type SWrap7 struct {
	Next SDriver
	F0   string
	F1   string
	F2   string
	F3   string
	seen string
}

func (a *SWrap7) Transact(fn func(string)) {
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

type Wrap8 struct {
	Next Driver
	F0   int
	F1   int
	F2   int
	F3   int
	seen int
}

func (a *Wrap8) Transact(fn func(int)) {
	closed := false
	a.Next.Transact(func(v int) {
		acc := 0
		acc += a.F1
		acc += a.F2
		acc += a.F3
		a.seen = acc
		if !closed {
			fn(v)
		}
	})
	closed = true
}

type SWrap8 struct {
	Next SDriver
	F0   string
	F1   string
	F2   string
	F3   string
	seen string
}

func (a *SWrap8) Transact(fn func(string)) {
	closed := false
	a.Next.Transact(func(v string) {
		acc := ""
		acc += a.F1
		acc += a.F2
		acc += a.F3
		a.seen = acc
		if !closed {
			fn(v)
		}
	})
	closed = true
}
