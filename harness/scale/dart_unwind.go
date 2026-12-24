package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("dart", "unwind", dartUnwind) }

// dartUnwind renders unwind (see unwind.go): the deepest level throws a Failure and the entry catches it. With -place app the
// library is files of the program, behind unwindlib.dart; with -place dep it is the hosted package unwindlib 1.0.0
// (dart_pubcache.go), behind lib/unwindlib.dart.
func dartUnwind(o Options) (Program, error) {
	lanes := dartLanes(o)
	ver, _, err := readToolchain(o.Root, "dart")
	if err != nil {
		return Program{}, err
	}
	env := "environment:\n  sdk: ^" + ver + "\n"
	dep := o.Place == PlaceDep
	srcDir, barrelImport, appImport, appPath := "", unwindLib+".dart", unwindLib+".dart", ""
	if dep {
		srcDir, barrelImport, appImport, appPath = "src/", "../"+unwindLib+".dart", "package:"+unwindLib+"/"+unwindLib+".dart", pubApp+"/"
	}
	var lib []Source
	var exports strings.Builder
	files := dartSplit(o.N, o.PerFile)
	for f := 0; f < files; f++ {
		var b strings.Builder
		if files > 1 {
			b.WriteString("import '" + barrelImport + "';\n") // the types and the next level
		}
		if f == 0 {
			for _, l := range lanes {
				dartUnwindTypes(&b, l)
			}
		}
		for i := f * o.PerFile; i < min(o.N, (f+1)*o.PerFile); i++ {
			for _, l := range lanes {
				dartUnwindLevel(&b, o, l, i)
			}
		}
		name := fmt.Sprintf("l%04d.dart", f)
		fmt.Fprintf(&exports, "export '%s%s';\n", srcDir, name)
		lib = append(lib, Source{srcDir + name, []byte(strings.TrimPrefix(b.String(), "\n"))})
	}
	lib = append(lib, Source{unwindLib + ".dart", []byte(exports.String())})

	file := dartUnitFile(0)
	path := appPath + file
	at := newLaneSites()
	w := &Writer{Indent: "  "}
	w.Line("import '" + appImport + "';")
	w.Line("import 'bench.dart';")
	for _, l := range lanes {
		src, sink := at.lane(l)
		w.Line("")
		w.Line(fmt.Sprintf("void %su0() {", l.Prefix))
		w.Open()
		w.Tok("final b = " + laneType(l, "Builder") + "(")
		src[0] = w.Tok(l.Source + "(").At(path)
		w.Tok("0));")
		w.End()
		w.Line("try {")
		w.Open()
		w.Tok(l.Prefix + "level0(b, ")
		src[2] = w.Tok(l.Source + "(").At(path)
		w.Tok("2), ")
		src[1] = w.Tok(l.Source + "(").At(path)
		w.Tok("1));")
		w.End()
		w.Close()
		w.Line("} on " + laneType(l, "Failure") + " catch (e) {")
		w.Open()
		sink[0] = w.Tok(l.Sink + "(").At(path)
		w.Tok("0, e.node.attr);")
		w.End()
		sink[1] = w.Tok(l.Sink + "(").At(path)
		w.Tok("1, e.builder.root.name);")
		w.End()
		w.Close()
		w.Line("}")
		sink[2] = w.Tok(l.Sink + "(").At(path)
		w.Tok("2, b.root.name);")
		w.End()
		w.Close()
		w.Line("}")
	}
	run := dartRunEntries(1, lanes, 3, func(l Lane) []string { return []string{l.Prefix + "u0();"} })
	app := []Source{{"bench.dart", []byte(dartBench)}, run, {file, w.Bytes()}}
	if !dep {
		return at.unwindProgram(o, lanes, append(app, lib...), 0), nil
	}
	pkg := []Source{{"pubspec.yaml", []byte("name: " + unwindLib + "\nversion: 1.0.0\n\n" + env)}}
	for _, s := range lib {
		pkg = append(pkg, Source{"lib/" + s.Name, s.Text})
	}
	hosted := dartHosted(unwindLib, ver, pkg)
	return at.unwindProgram(o, lanes, hosted.program(env, app), len(pkg)), nil
}

// dartUnwindTypes writes the types of a lane.
func dartUnwindTypes(b *strings.Builder, l Lane) {
	node, builder, failure := laneType(l, "Node"), laneType(l, "Builder"), laneType(l, "Failure")
	fmt.Fprintf(b, "\nclass %s {\n  %s name;\n  %s attr = %s;\n  final List<%s> kids = [];\n  %s(this.name);\n}\n", node, l.Type, l.Type, l.Zero, node, node)
	fmt.Fprintf(b, "\nclass %s {\n  final %s root;\n  late %s _cur = root;\n  %s(%s name) : root = %s(name);\n\n", builder, node, node, builder, l.Type, node)
	// no try: what throws leaves the current node in the builder
	fmt.Fprintf(b, "  %s element(%s name, void Function()? nest) {\n    final n = %s(name);\n    final p = _cur;\n    p.kids.add(n);\n", node, l.Type, node)
	b.WriteString("    if (nest != null) {\n      _cur = n;\n      nest();\n      _cur = p;\n    }\n    return n;\n  }\n\n")
	fmt.Fprintf(b, "  %s get cur => _cur;\n}\n", node)
	fmt.Fprintf(b, "\nclass %s implements Exception {\n  final %s builder;\n  final %s node;\n  %s(this.builder, this.node);\n}\n", failure, builder, node, failure)
}

// dartUnwindLevel writes level i, as goUnwindLevel.
func dartUnwindLevel(b *strings.Builder, o Options, l Lane, i int) {
	fmt.Fprintf(b, "\nvoid %slevel%d(%s b, %s v, %s a) {\n", l.Prefix, i, laneType(l, "Builder"), l.Type, l.Type)
	lit := func(k int) string {
		if l.Name == "string" {
			return fmt.Sprintf("'e%d'", unwindName(o, i, k))
		}
		return fmt.Sprint(unwindName(o, i, k))
	}
	last := o.knob("siblings") - 1
	for k := 0; k < last; k++ {
		fmt.Fprintf(b, "  b.element(%s, null);\n", lit(k))
	}
	if i < o.N-1 {
		fmt.Fprintf(b, "  b.element(%s, () => %slevel%d(b, v, a));\n}\n", lit(last), l.Prefix, i+1)
		return
	}
	b.WriteString("  b.element(v, () {\n    b.cur.attr = a;\n")
	if o.unwindThrows() {
		fmt.Fprintf(b, "    throw %s(b, b.cur);\n", laneType(l, "Failure"))
	}
	b.WriteString("  });\n}\n")
}
