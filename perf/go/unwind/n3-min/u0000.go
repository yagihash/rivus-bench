package main

func u0() {
	b := NewBuilder(source(0))
	defer func() {
		if r := recover(); r != nil {
			e := r.(*Failure)
			sink(0, e.Node.Attr)
			sink(1, e.Builder.Root.Name)
		}
		sink(2, b.Root.Name)
	}()
	Level0(b, source(2), source(1))
}

func s_u0() {
	b := NewSBuilder(sourceString(0))
	defer func() {
		if r := recover(); r != nil {
			e := r.(*SFailure)
			sinkString(0, e.Node.Attr)
			sinkString(1, e.Builder.Root.Name)
		}
		sinkString(2, b.Root.Name)
	}()
	SLevel0(b, sourceString(2), sourceString(1))
}
