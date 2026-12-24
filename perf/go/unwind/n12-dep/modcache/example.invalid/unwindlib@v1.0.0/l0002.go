package unwindlib

func Level10(b *Builder, v, a int) {
	b.Element(30, nil)
	b.Element(31, nil)
	b.Element(32, func() { Level11(b, v, a) })
}

func SLevel10(b *SBuilder, v, a string) {
	b.Element("e30", nil)
	b.Element("e31", nil)
	b.Element("e32", func() { SLevel11(b, v, a) })
}

func Level11(b *Builder, v, a int) {
	b.Element(33, nil)
	b.Element(34, nil)
	b.Element(v, func() {
		b.Cur().Attr = a
		panic(&Failure{b, b.Cur()})
	})
}

func SLevel11(b *SBuilder, v, a string) {
	b.Element("e33", nil)
	b.Element("e34", nil)
	b.Element(v, func() {
		b.Cur().Attr = a
		panic(&SFailure{b, b.Cur()})
	})
}
