package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("go", "adapters", goAdapters) }

// goAdapters renders adapters (see adapters.go). With -place app the library is files of package main; with -place dep it is the
// module example.invalid/adapterlib v1.0.0 in a module cache of the program's own (go_modcache.go).
func goAdapters(o Options) (Program, error) {
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	dep := o.Place == PlaceDep
	pkg, q := "main", ""
	if dep {
		pkg, q = adapterLib, adapterLib+"."
	}
	var lib []Source
	for f := 0; f < goFiles(o.N, o.PerFile); f++ {
		var b strings.Builder
		b.WriteString("package " + pkg + "\n")
		if f == 0 {
			for _, l := range lanes {
				fmt.Fprintf(&b, "\ntype %s interface {\n\tTransact(fn func(%s))\n}\n", adapterType(l, "Driver"), l.Type)
			}
		}
		for c := f * o.PerFile; c < o.N && goFileOf(c, o.PerFile) == f; c++ {
			for _, l := range lanes {
				goAdapterClass(&b, o, l, c)
			}
		}
		lib = append(lib, Source{fmt.Sprintf("l%04d.go", f), []byte(b.String())})
	}

	file := goUnitFile(0)
	at := newAdapterSites()
	w := &Writer{Indent: "\t"}
	w.Line("package main")
	if dep {
		w.Line("")
		w.Line(`import "example.invalid/` + adapterLib + `"`)
	}
	levels := adapterLevels(o.N, o.knob("rewrap"))
	for _, l := range lanes {
		src, sink := at.lane(l)
		w.Line("")
		w.Line(fmt.Sprintf("func %slogged(v %s) {", l.Prefix, l.Type))
		w.Open()
		sink[1] = w.Tok(l.Sink + "(").At(file)
		w.Tok("1, v)")
		w.End()
		w.Close()
		w.Line("}")
		w.Line("")
		w.Line(fmt.Sprintf("func %sbuild(tag %s) %s%s {", l.Prefix, l.Type, q, adapterType(l, "Driver")))
		w.Open()
		w.Tok("other := ")
		src[2] = w.Tok(l.Source + "(").At(file)
		w.Tok("2)")
		w.End()
		w.Tok(fmt.Sprintf("var d %s%s = &%s%s{F0: ", q, adapterType(l, "Driver"), q, adapterClass(l, 0)))
		src[0] = w.Tok(l.Source + "(").At(file)
		w.Tok("0)")
		w.Tok(goAdapterFields(o.knob("fields"), "other") + "}")
		w.End()
		for _, i := range levels {
			log := ""
			if i%adapterKinds == adapterLog {
				log = fmt.Sprintf("Log: func(v %s) { %slogged(v) }, ", l.Type, l.Prefix)
			}
			w.Line(fmt.Sprintf("d = &%s%s{Next: d, %sF0: tag%s}", q, adapterClass(l, i+1), log, goAdapterFields(o.knob("fields"), "other")))
		}
		w.Line("return d")
		w.Close()
		w.Line("}")
		w.Line("")
		w.Line(fmt.Sprintf("func %su0() {", l.Prefix))
		w.Open()
		w.Tok(l.Prefix + "build(")
		src[1] = w.Tok(l.Source + "(").At(file)
		w.Tok(fmt.Sprintf("1)).Transact(func(v %s) { ", l.Type))
		sink[0] = w.Tok(l.Sink + "(").At(file)
		w.Tok("0, v) })")
		w.End()
		w.Close()
		w.Line("}")
	}
	app := []Source{{file, w.Bytes()}, goRun(lanes, 3, nil, func(l Lane) []string { return []string{l.Prefix + "u0()"} })}
	srcs := []Source{{"bench.go", []byte(goBench)}}
	libFiles := 0
	if dep {
		root, cache, err := goCached(mod, "example.invalid/"+adapterLib, lib)
		if err != nil {
			return Program{}, err
		}
		mod, lib, libFiles = root, cache, len(lib)+1 // the sources and go.mod
	}
	srcs = append(append(append(srcs, mod), lib...), app...)
	return at.program(o, lanes, srcs, libFiles), nil
}

// goAdapterFields are the values of the fields F1.. in a composite literal.
func goAdapterFields(f int, v string) string {
	var b strings.Builder
	for i := 1; i < f; i++ {
		fmt.Fprintf(&b, ", F%d: %s", i, v)
	}
	return b.String()
}

// goAdapterClass writes class c: its struct, as gofmt aligns it, and its Transact.
func goAdapterClass(b *strings.Builder, o Options, l Lane, c int) {
	name, driver := adapterClass(l, c), adapterType(l, "Driver")
	kind := (c - 1) % adapterKinds // of a wrapper
	var fields [][2]string
	if c > 0 {
		fields = append(fields, [2]string{"Next", driver})
		if kind == adapterLog {
			fields = append(fields, [2]string{"Log", "func(" + l.Type + ")"})
		}
	}
	for i := 0; i < o.knob("fields"); i++ {
		fields = append(fields, [2]string{fmt.Sprintf("F%d", i), l.Type})
	}
	if c > 0 {
		fields = append(fields, [2]string{"seen", l.Type})
	}
	width := 0
	for _, f := range fields {
		width = max(width, len(f[0]))
	}
	fmt.Fprintf(b, "\ntype %s struct {\n", name)
	for _, f := range fields {
		fmt.Fprintf(b, "\t%-*s %s\n", width, f[0], f[1])
	}
	fmt.Fprintf(b, "}\n\nfunc (a *%s) Transact(fn func(%s)) {\n", name, l.Type)
	if c == 0 {
		b.WriteString("\tfn(a.F0)\n}\n")
		return
	}
	switch kind {
	case adapterDefer:
		b.WriteString("\tvar later []func()\n")
	case adapterClose:
		b.WriteString("\tclosed := false\n")
	}
	fmt.Fprintf(b, "\ta.Next.Transact(func(v %s) {\n\t\tacc := %s\n", l.Type, l.Zero)
	for i := 1; i < o.knob("fields"); i++ {
		fmt.Fprintf(b, "\t\tacc += a.F%d\n", i)
	}
	b.WriteString("\t\ta.seen = acc\n")
	switch kind {
	case adapterLog:
		b.WriteString("\t\ta.Log(a.F0)\n\t\tfn(v)\n\t})\n")
	case adapterDefer:
		b.WriteString("\t\tlater = append(later, func() { fn(v) })\n\t})\n\tfor _, f := range later {\n\t\tf()\n\t}\n")
	case adapterClose:
		b.WriteString("\t\tif !closed {\n\t\t\tfn(v)\n\t\t}\n\t})\n\tclosed = true\n")
	}
	b.WriteString("}\n")
}
