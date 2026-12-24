package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("rust", "funnel", rustFunnel) }

// rustFunnel renders funnel (see funnel.go). With -place app the library is the module funnellib/ of the program; with -place dep it
// is the path crate funnellib. The library is not generic, so monomorphisation does not give each call site a copy of its own.
func rustFunnel(o Options) (Program, error) {
	lanes := rustLanes(o)
	dep := o.Place == PlaceDep
	dir, use := funnelLib+"/", "use crate::"+funnelLib+"::*;"
	if dep {
		dir, use = funnelLib+"/src/", "use "+funnelLib+"::*;"
	}
	var b strings.Builder
	levels := o.knob("levels")
	for _, l := range lanes {
		fun := "Box<dyn Fn() -> " + l.Type + ">"
		exec := func(k int) string { return fmt.Sprintf("%sexec%d", l.Prefix, k) }
		fmt.Fprintf(&b, "\npub fn %srun(f: %s) -> %s {\n    %s(Box::new(move || f()))\n}\n", l.Prefix, fun, l.Type, exec(1))
		for k := 1; k <= levels; k++ {
			body := "f()"
			if k < levels {
				body = fmt.Sprintf("%s(Box::new(move || f()))", exec(k+1))
			}
			fmt.Fprintf(&b, "\nfn %s(f: %s) -> %s {\n    %s\n}\n", exec(k), fun, l.Type, body)
		}
	}
	lib := []Source{{dir + "l0000.rs", []byte(strings.TrimPrefix(b.String(), "\n"))}}
	mods := "pub mod l0000;\npub use l0000::*;\n"

	at := newLaneSites()
	captures := o.knob("captures")
	var app []Source
	var units []string
	calls, sources := map[string][]string{}, map[string]int{}
	for f := 0; f < rustFiles(o.N, o.PerFile); f++ {
		file := rustFile(f)
		units = append(units, rustMod(f))
		w := &Writer{Indent: "    "}
		w.Line(rustUses(lanes))
		w.Line(use)
		if f == 0 {
			for _, l := range lanes {
				w.Line("")
				if l.Name == "string" {
					w.Line("thread_local!(static S_SEEN: std::cell::RefCell<String> = const { std::cell::RefCell::new(String::new()) });")
					w.Line("")
					w.Line("pub fn s_seen(v: &str) {")
					w.Open()
					w.Line("S_SEEN.with(|s| *s.borrow_mut() = v.to_string());")
				} else {
					w.Line("thread_local!(static SEEN: std::cell::Cell<i64> = const { std::cell::Cell::new(0) });")
					w.Line("")
					w.Line("pub fn seen(v: i64) {")
					w.Open()
					w.Line("SEEN.with(|s| s.set(v));")
				}
				w.Close()
				w.Line("}")
			}
		} else {
			w.Line("use crate::" + rustMod(0) + "::*;")
		}
		for i := f * o.PerFile; i < min(o.N, (f+1)*o.PerFile); i++ {
			from, to := funnelSite(i, o.N)
			for _, l := range lanes {
				src, sink := at.lane(l)
				lit, ret, amp := l.Lit, "c0", ""
				if l.Name == "string" {
					lit, ret, amp = "String::from("+l.Lit+")", "c0.clone()", "&"
				}
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %ssite%d() {", l.Prefix, i))
				w.Open()
				if from < 0 {
					w.Line("let c0 = " + lit + ";")
				} else {
					w.Tok("let c0 = ")
					src[from] = w.Tok(l.Source + "(").At(file)
					w.Tok(fmt.Sprintf("%d);", from))
					w.End()
				}
				for j := 1; j < captures; j++ {
					w.Line(fmt.Sprintf("let c%d = %s;", j, lit))
				}
				if to >= 0 {
					sink[to] = w.Tok(l.Sink + "(").At(file)
					w.Tok(fmt.Sprintf("%d, %s", to, amp))
				}
				w.Tok(l.Prefix + "run(Box::new(move || {")
				w.End()
				w.Open()
				for j := 1; j < captures; j++ {
					w.Line(fmt.Sprintf("%sseen(%sc%d);", l.Prefix, amp, j))
				}
				w.Line(ret)
				w.Close()
				if to >= 0 {
					w.Line("})));")
				} else {
					w.Line("}));")
				}
				w.Close()
				w.Line("}")
				calls[l.Name] = append(calls[l.Name], fmt.Sprintf("crate::%s::%ssite%d()", rustMod(f), l.Prefix, i))
				sources[l.Name] = 3
			}
		}
		app = append(app, Source{file, w.Bytes()})
	}

	var srcs []Source
	if dep {
		srcs = append([]Source{{funnelLib + "/Cargo.toml", []byte(rustLibCargo(funnelLib))},
			{dir + "lib.rs", []byte("#![allow(unused)]\n\n" + mods)}}, lib...)
		srcs = append(srcs, rustPathDep(rustSupport(len(units)), funnelLib)...)
	} else {
		srcs = append([]Source{{dir + "mod.rs", []byte(mods)}}, lib...)
		srcs = append(srcs, rustSupportMods(append([]string{funnelLib}, units...))...)
	}
	srcs = append(append(srcs, app...), rustRun(calls, sources))
	return funnelProgram(o, at, lanes, srcs, len(lib)+2), nil // the source, lib.rs and Cargo.toml
}
