package unwindlib

func Level5(b *Builder, v, a int) {
	b.Element(15, nil)
	b.Element(16, nil)
	b.Element(17, func() { Level6(b, v, a) })
}

func SLevel5(b *SBuilder, v, a string) {
	b.Element("e15", nil)
	b.Element("e16", nil)
	b.Element("e17", func() { SLevel6(b, v, a) })
}

func Level6(b *Builder, v, a int) {
	b.Element(18, nil)
	b.Element(19, nil)
	b.Element(20, func() { Level7(b, v, a) })
}

func SLevel6(b *SBuilder, v, a string) {
	b.Element("e18", nil)
	b.Element("e19", nil)
	b.Element("e20", func() { SLevel7(b, v, a) })
}

func Level7(b *Builder, v, a int) {
	b.Element(21, nil)
	b.Element(22, nil)
	b.Element(23, func() { Level8(b, v, a) })
}

func SLevel7(b *SBuilder, v, a string) {
	b.Element("e21", nil)
	b.Element("e22", nil)
	b.Element("e23", func() { SLevel8(b, v, a) })
}

func Level8(b *Builder, v, a int) {
	b.Element(24, nil)
	b.Element(25, nil)
	b.Element(26, func() { Level9(b, v, a) })
}

func SLevel8(b *SBuilder, v, a string) {
	b.Element("e24", nil)
	b.Element("e25", nil)
	b.Element("e26", func() { SLevel9(b, v, a) })
}

func Level9(b *Builder, v, a int) {
	b.Element(27, nil)
	b.Element(28, nil)
	b.Element(29, func() { Level10(b, v, a) })
}

func SLevel9(b *SBuilder, v, a string) {
	b.Element("e27", nil)
	b.Element("e28", nil)
	b.Element("e29", func() { SLevel10(b, v, a) })
}
