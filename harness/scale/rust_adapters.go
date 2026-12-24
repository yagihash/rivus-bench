package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("rust", "adapters", rustAdapters) }

// rustAdapters renders adapters (see adapters.go). With -place app the library is the module adapterlib/ of the program; with
// -place dep it is the path crate adapterlib. A defer wrapper keeps the values and calls f after the inner call, because a
// borrowed f cannot be stored.
func rustAdapters(o Options) (Program, error) {
	lanes := rustLanes(o)
	dep := o.Place == PlaceDep
	dir, use := adapterLib+"/", "use crate::"+adapterLib+"::*;"
	if dep {
		dir, use = adapterLib+"/src/", "use "+adapterLib+"::*;"
	}
	var lib []Source
	var mods strings.Builder
	for f := 0; f < rustFiles(o.N, o.PerFile); f++ {
		var b strings.Builder
		if f > 0 {
			b.WriteString("use super::*;\n") // the traits, which l0000 declares
		} else {
			for i, l := range lanes {
				if i > 0 {
					b.WriteString("\n")
				}
				fmt.Fprintf(&b, "pub trait %s {\n    fn transact(&mut self, f: &mut dyn FnMut(%s));\n}\n", adapterType(l, "Driver"), l.Type)
			}
		}
		for c := f * o.PerFile; c < min(o.N, (f+1)*o.PerFile); c++ {
			for _, l := range lanes {
				rustAdapterClass(&b, o, l, c)
			}
		}
		name := fmt.Sprintf("l%04d", f)
		fmt.Fprintf(&mods, "pub mod %[1]s;\npub use %[1]s::*;\n", name)
		lib = append(lib, Source{dir + name + ".rs", []byte(b.String())})
	}

	file := rustFile(0)
	at := newAdapterSites()
	w := &Writer{Indent: "    "}
	w.Line(rustUses(lanes))
	w.Line(use)
	levels := adapterLevels(o.N, o.knob("rewrap"))
	calls, sources := map[string][]string{}, map[string]int{}
	for _, l := range lanes {
		src, sink := at.lane(l)
		driver := adapterType(l, "Driver")
		tag, other := "tag", "other"
		if l.Name == "string" {
			tag, other = "tag.clone()", "other.clone()"
		}
		var others, zero strings.Builder
		for i := 1; i < o.knob("fields"); i++ {
			fmt.Fprintf(&others, ", f%d: %s", i, other)
		}
		zero.WriteString("0")
		if l.Name == "string" {
			zero.Reset()
			zero.WriteString("String::new()")
		}
		w.Line("")
		w.Line(fmt.Sprintf("pub fn %slogged(v: %s) {", l.Prefix, l.Type))
		w.Open()
		sink[1] = w.Tok(l.Sink + "(").At(file)
		w.Tok("1, " + ampOf(l) + "v);")
		w.End()
		w.Close()
		w.Line("}")
		w.Line("")
		w.Line(fmt.Sprintf("pub fn %sbuild(tag: %s) -> Box<dyn %s> {", l.Prefix, l.Type, driver))
		w.Open()
		w.Tok("let other = ")
		src[2] = w.Tok(l.Source + "(").At(file)
		w.Tok("2);")
		w.End()
		w.Tok(fmt.Sprintf("let mut d: Box<dyn %s> = Box::new(%s { f0: ", driver, adapterClass(l, 0)))
		src[0] = w.Tok(l.Source + "(").At(file)
		w.Tok("0)" + others.String() + " });")
		w.End()
		for _, i := range levels {
			log := ""
			if i%adapterKinds == adapterLog {
				log = fmt.Sprintf("log: Box::new(|v| %slogged(v)), ", l.Prefix)
			}
			w.Line(fmt.Sprintf("d = Box::new(%s { next: d, %sf0: %s%s, seen: %s });", adapterClass(l, i+1), log, tag, others.String(), zero.String()))
		}
		w.Line("d")
		w.Close()
		w.Line("}")
		w.Line("")
		w.Line(fmt.Sprintf("pub fn %su0() {", l.Prefix))
		w.Open()
		w.Tok(l.Prefix + "build(")
		src[1] = w.Tok(l.Source + "(").At(file)
		w.Tok("1)).transact(&mut |v| ")
		sink[0] = w.Tok(l.Sink + "(").At(file)
		w.Tok("0, " + ampOf(l) + "v));")
		w.End()
		w.Close()
		w.Line("}")
		calls[l.Name] = []string{fmt.Sprintf("crate::%s::%su0()", rustMod(0), l.Prefix)}
		sources[l.Name] = 3
	}

	var srcs []Source
	if dep {
		srcs = append([]Source{{adapterLib + "/Cargo.toml", []byte(rustLibCargo(adapterLib))},
			{dir + "lib.rs", []byte("#![allow(unused)]\n\n" + mods.String())}}, lib...)
		srcs = append(srcs, rustPathDep(rustSupport(1), adapterLib)...)
	} else {
		srcs = append([]Source{{dir + "mod.rs", []byte(mods.String())}}, lib...)
		srcs = append(srcs, rustSupportMods([]string{adapterLib, rustMod(0)})...)
	}
	srcs = append(srcs, Source{file, w.Bytes()}, rustRun(calls, sources))
	return at.program(o, lanes, srcs, len(lib)+2), nil // the sources, lib.rs and Cargo.toml
}

// rustAdapterClass writes class c: its struct and its impl.
func rustAdapterClass(b *strings.Builder, o Options, l Lane, c int) {
	name, driver := adapterClass(l, c), adapterType(l, "Driver")
	kind := (c - 1) % adapterKinds // of a wrapper
	fmt.Fprintf(b, "\npub struct %s {\n", name)
	if c > 0 {
		fmt.Fprintf(b, "    pub next: Box<dyn %s>,\n", driver)
		if kind == adapterLog {
			fmt.Fprintf(b, "    pub log: Box<dyn Fn(%s)>,\n", l.Type)
		}
	}
	for i := 0; i < o.knob("fields"); i++ {
		fmt.Fprintf(b, "    pub f%d: %s,\n", i, l.Type)
	}
	if c > 0 {
		fmt.Fprintf(b, "    pub seen: %s,\n", l.Type)
	}
	fmt.Fprintf(b, "}\n\nimpl %s for %s {\n    fn transact(&mut self, f: &mut dyn FnMut(%s)) {\n", driver, name, l.Type)
	f0, acc, field := "self.f0", "0", "self.f"
	if l.Name == "string" {
		f0, acc, field = "self.f0.clone()", "String::new()", "&self.f"
	}
	if c == 0 {
		fmt.Fprintf(b, "        f(%s);\n    }\n}\n", f0)
		return
	}
	switch kind {
	case adapterDefer:
		b.WriteString("        let mut later = Vec::new();\n")
	case adapterClose:
		b.WriteString("        let closed = std::cell::Cell::new(false);\n")
	}
	fmt.Fprintf(b, "        self.next.transact(&mut |v| {\n            let mut acc = %s;\n", acc)
	for i := 1; i < o.knob("fields"); i++ {
		fmt.Fprintf(b, "            acc += %s%d;\n", field, i)
	}
	b.WriteString("            self.seen = acc;\n")
	switch kind {
	case adapterLog:
		fmt.Fprintf(b, "            (self.log)(%s);\n            f(v);\n        });\n", f0)
	case adapterDefer:
		b.WriteString("            later.push(v);\n        });\n        for v in later {\n            f(v);\n        }\n")
	case adapterClose:
		b.WriteString("            if !closed.get() {\n                f(v);\n            }\n        });\n        closed.set(true);\n")
	}
	b.WriteString("    }\n}\n")
}
