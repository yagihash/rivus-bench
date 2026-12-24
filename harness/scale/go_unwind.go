package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("go", "unwind", goUnwind) }

// goUnwind renders unwind (see unwind.go): the deepest level panics with a *Failure and the entry recovers it. With -place app the
// library is files of package main; with -place dep it is the module example.invalid/unwindlib v1.0.0 in a module cache of the
// program's own (go_modcache.go).
func goUnwind(o Options) (Program, error) {
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	dep := o.Place == PlaceDep
	pkg, q := "main", ""
	if dep {
		pkg, q = unwindLib, unwindLib+"."
	}
	var lib []Source
	for f := 0; f < goFiles(o.N, o.PerFile); f++ {
		var b strings.Builder
		b.WriteString("package " + pkg + "\n")
		if f == 0 {
			for _, l := range lanes {
				goUnwindTypes(&b, l)
			}
		}
		for i := f * o.PerFile; i < o.N && goFileOf(i, o.PerFile) == f; i++ {
			for _, l := range lanes {
				goUnwindLevel(&b, o, l, i)
			}
		}
		lib = append(lib, Source{fmt.Sprintf("l%04d.go", f), []byte(b.String())})
	}

	file := goUnitFile(0)
	at := newLaneSites()
	w := &Writer{Indent: "\t"}
	w.Line("package main")
	if dep {
		w.Line("")
		w.Line(`import "example.invalid/` + unwindLib + `"`)
	}
	for _, l := range lanes {
		src, sink := at.lane(l)
		w.Line("")
		w.Line(fmt.Sprintf("func %su0() {", l.Prefix))
		w.Open()
		w.Tok("b := " + q + "New" + laneType(l, "Builder") + "(")
		src[0] = w.Tok(l.Source + "(").At(file)
		w.Tok("0))")
		w.End()
		w.Line("defer func() {")
		w.Open()
		w.Line("if r := recover(); r != nil {")
		w.Open()
		w.Line(fmt.Sprintf("e := r.(*%s%s)", q, laneType(l, "Failure")))
		sink[0] = w.Tok(l.Sink + "(").At(file)
		w.Tok("0, e.Node.Attr)")
		w.End()
		sink[1] = w.Tok(l.Sink + "(").At(file)
		w.Tok("1, e.Builder.Root.Name)")
		w.End()
		w.Close()
		w.Line("}")
		sink[2] = w.Tok(l.Sink + "(").At(file)
		w.Tok("2, b.Root.Name)")
		w.End()
		w.Close()
		w.Line("}()")
		w.Tok(q + laneType(l, "Level0") + "(b, ")
		src[2] = w.Tok(l.Source + "(").At(file)
		w.Tok("2), ")
		src[1] = w.Tok(l.Source + "(").At(file)
		w.Tok("1))")
		w.End()
		w.Close()
		w.Line("}")
	}
	app := []Source{{file, w.Bytes()}, goRun(lanes, 3, nil, func(l Lane) []string { return []string{l.Prefix + "u0()"} })}
	srcs := []Source{{"bench.go", []byte(goBench)}}
	libFiles := 0
	if dep {
		root, cache, err := goCached(mod, "example.invalid/"+unwindLib, lib)
		if err != nil {
			return Program{}, err
		}
		mod, lib, libFiles = root, cache, len(lib)+1 // the sources and go.mod
	}
	srcs = append(append(append(srcs, mod), lib...), app...)
	return at.unwindProgram(o, lanes, srcs, libFiles), nil
}

// goUnwindTypes writes the types of a lane, as gofmt aligns them, and the builder's functions.
func goUnwindTypes(b *strings.Builder, l Lane) {
	node, builder, failure := laneType(l, "Node"), laneType(l, "Builder"), laneType(l, "Failure")
	fmt.Fprintf(b, "\ntype %s struct {\n\tName %s\n\tAttr %s\n\tKids []*%s\n}\n", node, l.Type, l.Type, node)
	fmt.Fprintf(b, "\ntype %s struct {\n\tRoot *%s\n\tcur  *%s\n}\n", builder, node, node)
	fmt.Fprintf(b, "\ntype %s struct {\n\tBuilder *%s\n\tNode    *%s\n}\n", failure, builder, node)
	fmt.Fprintf(b, "\nfunc New%s(name %s) *%s {\n\troot := &%s{Name: name}\n\treturn &%s{Root: root, cur: root}\n}\n", builder, l.Type, builder, node, builder)
	// no defer: what throws leaves the current node in the builder
	fmt.Fprintf(b, "\nfunc (b *%s) Element(name %s, nest func()) *%s {\n\tn := &%s{Name: name}\n\tp := b.cur\n\tp.Kids = append(p.Kids, n)\n", builder, l.Type, node, node)
	b.WriteString("\tif nest != nil {\n\t\tb.cur = n\n\t\tnest()\n\t\tb.cur = p\n\t}\n\treturn n\n}\n")
	fmt.Fprintf(b, "\nfunc (b *%s) Cur() *%s {\n\treturn b.cur\n}\n", builder, node)
}

// goUnwindLevel writes level i: -siblings elements, the last of which calls the next level, or, at the deepest one, takes the name v
// and the attribute a and throws.
func goUnwindLevel(b *strings.Builder, o Options, l Lane, i int) {
	fmt.Fprintf(b, "\nfunc %s(b *%s, v, a %s) {\n", laneType(l, fmt.Sprintf("Level%d", i)), laneType(l, "Builder"), l.Type)
	for k := 0; k < o.knob("siblings")-1; k++ {
		lit := fmt.Sprint(unwindName(o, i, k))
		if l.Name == "string" {
			lit = `"e` + lit + `"`
		}
		fmt.Fprintf(b, "\tb.Element(%s, nil)\n", lit)
	}
	if i < o.N-1 {
		lit := fmt.Sprint(unwindName(o, i, o.knob("siblings")-1))
		if l.Name == "string" {
			lit = `"e` + lit + `"`
		}
		fmt.Fprintf(b, "\tb.Element(%s, func() { %s(b, v, a) })\n}\n", lit, laneType(l, fmt.Sprintf("Level%d", i+1)))
		return
	}
	b.WriteString("\tb.Element(v, func() {\n\t\tb.Cur().Attr = a\n")
	if o.unwindThrows() {
		fmt.Fprintf(b, "\t\tpanic(&%s{b, b.Cur()})\n", laneType(l, "Failure"))
	}
	b.WriteString("\t})\n}\n")
}
