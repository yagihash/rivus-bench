package unwindlib

type Node struct {
	Name int
	Attr int
	Kids []*Node
}

type Builder struct {
	Root *Node
	cur  *Node
}

type Failure struct {
	Builder *Builder
	Node    *Node
}

func NewBuilder(name int) *Builder {
	root := &Node{Name: name}
	return &Builder{Root: root, cur: root}
}

func (b *Builder) Element(name int, nest func()) *Node {
	n := &Node{Name: name}
	p := b.cur
	p.Kids = append(p.Kids, n)
	if nest != nil {
		b.cur = n
		nest()
		b.cur = p
	}
	return n
}

func (b *Builder) Cur() *Node {
	return b.cur
}

type SNode struct {
	Name string
	Attr string
	Kids []*SNode
}

type SBuilder struct {
	Root *SNode
	cur  *SNode
}

type SFailure struct {
	Builder *SBuilder
	Node    *SNode
}

func NewSBuilder(name string) *SBuilder {
	root := &SNode{Name: name}
	return &SBuilder{Root: root, cur: root}
}

func (b *SBuilder) Element(name string, nest func()) *SNode {
	n := &SNode{Name: name}
	p := b.cur
	p.Kids = append(p.Kids, n)
	if nest != nil {
		b.cur = n
		nest()
		b.cur = p
	}
	return n
}

func (b *SBuilder) Cur() *SNode {
	return b.cur
}

func Level0(b *Builder, v, a int) {
	b.Element(0, nil)
	b.Element(1, nil)
	b.Element(2, func() { Level1(b, v, a) })
}

func SLevel0(b *SBuilder, v, a string) {
	b.Element("e0", nil)
	b.Element("e1", nil)
	b.Element("e2", func() { SLevel1(b, v, a) })
}

func Level1(b *Builder, v, a int) {
	b.Element(3, nil)
	b.Element(4, nil)
	b.Element(5, func() { Level2(b, v, a) })
}

func SLevel1(b *SBuilder, v, a string) {
	b.Element("e3", nil)
	b.Element("e4", nil)
	b.Element("e5", func() { SLevel2(b, v, a) })
}

func Level2(b *Builder, v, a int) {
	b.Element(6, nil)
	b.Element(7, nil)
	b.Element(8, func() { Level3(b, v, a) })
}

func SLevel2(b *SBuilder, v, a string) {
	b.Element("e6", nil)
	b.Element("e7", nil)
	b.Element("e8", func() { SLevel3(b, v, a) })
}

func Level3(b *Builder, v, a int) {
	b.Element(9, nil)
	b.Element(10, nil)
	b.Element(11, func() { Level4(b, v, a) })
}

func SLevel3(b *SBuilder, v, a string) {
	b.Element("e9", nil)
	b.Element("e10", nil)
	b.Element("e11", func() { SLevel4(b, v, a) })
}

func Level4(b *Builder, v, a int) {
	b.Element(12, nil)
	b.Element(13, nil)
	b.Element(14, func() { Level5(b, v, a) })
}

func SLevel4(b *SBuilder, v, a string) {
	b.Element("e12", nil)
	b.Element("e13", nil)
	b.Element("e14", func() { SLevel5(b, v, a) })
}
