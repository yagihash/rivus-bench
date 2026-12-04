package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type Reader interface {
	Read() int
}

type Writer interface {
	Write() int
}

// ReadWriter embeds two interfaces: its method set is both of theirs.
type ReadWriter interface {
	Reader
	Writer
}

type File struct{}

type Pipe struct{}

func (File) Read() int {rt.P("fixture.go:23:13 File.Read")
	rt.T(10)
	return 1
}

func (File) Write() int {rt.P("fixture.go:28:13 File.Write")
	rt.T(11)
	return 1
}

func (Pipe) Read() int {rt.P("fixture.go:33:13 Pipe.Read")
	rt.T(20)
	return 2
}

func (Pipe) Write() int {rt.P("fixture.go:38:13 Pipe.Write")
	rt.T(21)
	return 2
}

func fixture() {rt.P("fixture.go:43:6 fixture")
	rt.T(1)
	var rw ReadWriter
	if rt.D() {
		rw = File{}
	} else {
		rw = Pipe{}
	}
	rt.T(2)
	a := rw.Read()
	b := rw.Write()
	_, _ = a, b
	rt.T(9)
}
