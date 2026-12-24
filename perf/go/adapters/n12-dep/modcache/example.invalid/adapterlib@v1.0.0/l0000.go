package adapterlib

type Driver interface {
	Transact(fn func(int))
}

type SDriver interface {
	Transact(fn func(string))
}

type Real struct {
	F0 int
	F1 int
	F2 int
	F3 int
}

func (a *Real) Transact(fn func(int)) {
	fn(a.F0)
}

type SReal struct {
	F0 string
	F1 string
	F2 string
	F3 string
}

func (a *SReal) Transact(fn func(string)) {
	fn(a.F0)
}

type Wrap0 struct {
	Next Driver
	Log  func(int)
	F0   int
	F1   int
	F2   int
	F3   int
	seen int
}

func (a *Wrap0) Transact(fn func(int)) {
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

type SWrap0 struct {
	Next SDriver
	Log  func(string)
	F0   string
	F1   string
	F2   string
	F3   string
	seen string
}

func (a *SWrap0) Transact(fn func(string)) {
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

type Wrap1 struct {
	Next Driver
	F0   int
	F1   int
	F2   int
	F3   int
	seen int
}

func (a *Wrap1) Transact(fn func(int)) {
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

type SWrap1 struct {
	Next SDriver
	F0   string
	F1   string
	F2   string
	F3   string
	seen string
}

func (a *SWrap1) Transact(fn func(string)) {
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

type Wrap2 struct {
	Next Driver
	F0   int
	F1   int
	F2   int
	F3   int
	seen int
}

func (a *Wrap2) Transact(fn func(int)) {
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

type SWrap2 struct {
	Next SDriver
	F0   string
	F1   string
	F2   string
	F3   string
	seen string
}

func (a *SWrap2) Transact(fn func(string)) {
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

type Wrap3 struct {
	Next Driver
	Log  func(int)
	F0   int
	F1   int
	F2   int
	F3   int
	seen int
}

func (a *Wrap3) Transact(fn func(int)) {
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

type SWrap3 struct {
	Next SDriver
	Log  func(string)
	F0   string
	F1   string
	F2   string
	F3   string
	seen string
}

func (a *SWrap3) Transact(fn func(string)) {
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
