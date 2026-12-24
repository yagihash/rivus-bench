package main

import "example.invalid/unwindlib"

func u0() {
	b := unwindlib.NewBuilder(source(0))
	defer func() {
		if r := recover(); r != nil {
			e := r.(*unwindlib.Failure)
			sink(0, e.Node.Attr)
			sink(1, e.Builder.Root.Name)
		}
		sink(2, b.Root.Name)
	}()
	unwindlib.Level0(b, source(2), source(1))
}

func s_u0() {
	b := unwindlib.NewSBuilder(sourceString(0))
	defer func() {
		if r := recover(); r != nil {
			e := r.(*unwindlib.SFailure)
			sinkString(0, e.Node.Attr)
			sinkString(1, e.Builder.Root.Name)
		}
		sinkString(2, b.Root.Name)
	}()
	unwindlib.SLevel0(b, sourceString(2), sourceString(1))
}
