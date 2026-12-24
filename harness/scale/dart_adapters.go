package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("dart", "adapters", dartAdapters) }

// dartAdapters renders adapters (see adapters.go). With -place app the library is files of the program, behind adapterlib.dart;
// with -place dep it is the hosted package adapterlib 1.0.0 (dart_pubcache.go), behind lib/adapterlib.dart.
func dartAdapters(o Options) (Program, error) {
	lanes := dartLanes(o)
	ver, _, err := readToolchain(o.Root, "dart")
	if err != nil {
		return Program{}, err
	}
	env := "environment:\n  sdk: ^" + ver + "\n"
	dep := o.Place == PlaceDep
	srcDir, barrelImport, appImport, appPath := "", adapterLib+".dart", adapterLib+".dart", ""
	if dep {
		srcDir, barrelImport, appImport, appPath = "src/", "../"+adapterLib+".dart", "package:"+adapterLib+"/"+adapterLib+".dart", pubApp+"/"
	}
	var lib []Source
	var exports strings.Builder
	for f := 0; f < dartSplit(o.N, o.PerFile); f++ {
		var b strings.Builder
		if f > 0 {
			b.WriteString("import '" + barrelImport + "';\n") // the interfaces, which l0000 declares
		} else {
			for _, l := range lanes {
				fmt.Fprintf(&b, "\nabstract interface class %s {\n  void transact(void Function(%s) fn);\n}\n", adapterType(l, "Driver"), l.Type)
			}
		}
		for c := f * o.PerFile; c < min(o.N, (f+1)*o.PerFile); c++ {
			for _, l := range lanes {
				dartAdapterClass(&b, o, l, c)
			}
		}
		name := fmt.Sprintf("l%04d.dart", f)
		fmt.Fprintf(&exports, "export '%s%s';\n", srcDir, name)
		lib = append(lib, Source{srcDir + name, []byte(strings.TrimPrefix(b.String(), "\n"))})
	}
	lib = append(lib, Source{adapterLib + ".dart", []byte(exports.String())})

	file := dartUnitFile(0)
	path := appPath + file
	at := newAdapterSites()
	w := &Writer{Indent: "  "}
	w.Line("import '" + appImport + "';")
	w.Line("import 'bench.dart';")
	levels := adapterLevels(o.N, o.knob("rewrap"))
	for _, l := range lanes {
		src, sink := at.lane(l)
		driver := adapterType(l, "Driver")
		w.Line("")
		w.Line(fmt.Sprintf("void %slogged(%s v) {", l.Prefix, l.Type))
		w.Open()
		sink[1] = w.Tok(l.Sink + "(").At(path)
		w.Tok("1, v);")
		w.End()
		w.Close()
		w.Line("}")
		w.Line("")
		w.Line(fmt.Sprintf("%s %sbuild(%s tag) {", driver, l.Prefix, l.Type))
		w.Open()
		w.Tok("final other = ")
		src[2] = w.Tok(l.Source + "(").At(path)
		w.Tok("2);")
		w.End()
		others := strings.Repeat(", other", o.knob("fields")-1)
		w.Tok(fmt.Sprintf("%s d = %s(", driver, adapterClass(l, 0)))
		src[0] = w.Tok(l.Source + "(").At(path)
		w.Tok("0)" + others + ");")
		w.End()
		for _, i := range levels {
			log := ""
			if i%adapterKinds == adapterLog {
				log = fmt.Sprintf("(v) => %slogged(v), ", l.Prefix)
			}
			w.Line(fmt.Sprintf("d = %s(d, %stag%s);", adapterClass(l, i+1), log, others))
		}
		w.Line("return d;")
		w.Close()
		w.Line("}")
		w.Line("")
		w.Line(fmt.Sprintf("void %su0() {", l.Prefix))
		w.Open()
		w.Tok(l.Prefix + "build(")
		src[1] = w.Tok(l.Source + "(").At(path)
		w.Tok("1)).transact((v) => ")
		sink[0] = w.Tok(l.Sink + "(").At(path)
		w.Tok("0, v));")
		w.End()
		w.Close()
		w.Line("}")
	}
	run := dartRunEntries(1, lanes, 3, func(l Lane) []string { return []string{l.Prefix + "u0();"} })
	app := []Source{{"bench.dart", []byte(dartBench)}, run, {file, w.Bytes()}}
	if !dep {
		return at.program(o, lanes, append(app, lib...), 0), nil
	}
	pkg := []Source{{"pubspec.yaml", []byte("name: " + adapterLib + "\nversion: 1.0.0\n\n" + env)}}
	for _, s := range lib {
		pkg = append(pkg, Source{"lib/" + s.Name, s.Text})
	}
	hosted := dartHosted(adapterLib, ver, pkg)
	return at.program(o, lanes, hosted.program(env, app), len(pkg)), nil
}

// dartAdapterClass writes class c.
func dartAdapterClass(b *strings.Builder, o Options, l Lane, c int) {
	name, driver := adapterClass(l, c), adapterType(l, "Driver")
	kind := (c - 1) % adapterKinds // of a wrapper
	var params []string
	fmt.Fprintf(b, "\nclass %s implements %s {\n", name, driver)
	if c > 0 {
		fmt.Fprintf(b, "  %s next;\n", driver)
		params = append(params, "this.next")
		if kind == adapterLog {
			fmt.Fprintf(b, "  void Function(%s) log;\n", l.Type)
			params = append(params, "this.log")
		}
	}
	for i := 0; i < o.knob("fields"); i++ {
		fmt.Fprintf(b, "  %s f%d;\n", l.Type, i)
		params = append(params, fmt.Sprintf("this.f%d", i))
	}
	if c > 0 {
		fmt.Fprintf(b, "  %s seen = %s;\n", l.Type, l.Zero)
	}
	fmt.Fprintf(b, "  %s(%s);\n\n  @override\n  void transact(void Function(%s) fn) {\n", name, strings.Join(params, ", "), l.Type)
	if c == 0 {
		b.WriteString("    fn(f0);\n  }\n}\n")
		return
	}
	switch kind {
	case adapterDefer:
		b.WriteString("    final later = <void Function()>[];\n")
	case adapterClose:
		b.WriteString("    var closed = false;\n")
	}
	fmt.Fprintf(b, "    next.transact((v) {\n      var acc = %s;\n", l.Zero)
	for i := 1; i < o.knob("fields"); i++ {
		fmt.Fprintf(b, "      acc += f%d;\n", i)
	}
	b.WriteString("      seen = acc;\n")
	switch kind {
	case adapterLog:
		b.WriteString("      log(f0);\n      fn(v);\n    });\n")
	case adapterDefer:
		b.WriteString("      later.add(() => fn(v));\n    });\n    for (final f in later) {\n      f();\n    }\n")
	case adapterClose:
		b.WriteString("      if (!closed) {\n        fn(v);\n      }\n    });\n    closed = true;\n")
	}
	b.WriteString("  }\n}\n")
}
