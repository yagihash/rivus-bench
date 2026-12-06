package scale

import (
	"fmt"
	"strings"
)

// The Rust base of G11 (docs/G11-PLAN.md §2.4, §5a): the Lane values, the support file, the file splitter, run.rs, main.rs and
// Cargo.toml. The shapes are in rust_<shape>.go and the check in rust_check.go.

func init() { RegisterLang("rust", checkRust) }

// The two lanes of Rust. The string lane's helpers have the prefix s_; `sink_string` takes a &str, so a String is passed as &x.
var (
	rustInt = Lane{Name: "int", Type: "i64", Source: "source", Sink: "sink", Lit: "1", Zero: "0",
		Step: func(x, c string) string { return x + " + " + c },
		Cond: func(x string) string { return x + " >= 0" }}
	rustString = Lane{Name: "string", Type: "String", Source: "source_string", Sink: "sink_string", Lit: `"a"`, Zero: `""`, Prefix: "s_",
		Step: func(x, c string) string { return fmt.Sprintf("format!(\"{}{}\", %s, %s)", x, c) },
		Cond: func(x string) string { return x + ".len() > 5" }}
)

func rustLanes(o Options) []Lane {
	var ls []Lane
	for _, n := range o.Lanes() {
		if n == "int" {
			ls = append(ls, rustInt)
		} else {
			ls = append(ls, rustString)
		}
	}
	return ls
}

// rustBench is bench.rs: the same text for every shape. The state is per thread, and the passes all run in the one thread that main
// starts with a stack of 256 MiB (so that scc and the drop of nest do not overflow at a moderate N).
const rustBench = `use std::cell::RefCell;
use std::collections::BTreeMap;

struct State {
    lane: u8, // 0: nothing selected, 1: int, 2: string
    id: i64,
    val: i64,
    ints: BTreeMap<i64, i64>,
    strs: BTreeMap<i64, String>,
}

thread_local! {
    static ST: RefCell<State> = const { RefCell::new(State { lane: 0, id: -1, val: 0, ints: BTreeMap::new(), strs: BTreeMap::new() }) };
}

pub fn source(k: i64) -> i64 {
    ST.with(|s| {
        let s = s.borrow();
        if s.lane == 1 && s.id == k { s.val } else { 7 * k + 3 }
    })
}

pub fn source_string(k: i64) -> String {
    ST.with(|s| {
        let s = s.borrow();
        if s.lane == 2 && s.id == k { format!("src{}", s.val) } else { format!("const{}", k) }
    })
}

pub fn sink(j: i64, v: i64) {
    ST.with(|s| {
        s.borrow_mut().ints.insert(j, v);
    });
}

pub fn sink_string(j: i64, v: &str) {
    ST.with(|s| {
        s.borrow_mut().strs.insert(j, v.to_string());
    });
}

fn pass(lane: u8, k: i64, v: i64) -> String {
    ST.with(|s| {
        let mut s = s.borrow_mut();
        s.lane = lane;
        s.id = k;
        s.val = v;
        s.ints.clear();
        s.strs.clear();
    });
    if lane == 1 { crate::run::run_int() } else { crate::run::run_string() }
    ST.with(|s| {
        let s = s.borrow();
        let mut parts: Vec<String> = Vec::new();
        if lane == 1 {
            for (j, x) in &s.ints {
                parts.push(format!("\"{}\":{}", j, x));
            }
        } else {
            for (j, x) in &s.strs {
                parts.push(format!("\"{}\":\"{}\"", j, x));
            }
        }
        format!("{{{}}}", parts.join(","))
    })
}

fn run_all(flows: Option<String>) {
    let Some(list) = flows else {
        crate::run::run_int();
        crate::run::run_string();
        return;
    };
    let vals: Vec<i64> = list.split(',').map(|v| v.parse().unwrap()).collect();
    let mut passes: Vec<String> = Vec::new();
    for (lane, name, count) in [(1u8, "int", crate::run::SOURCES_INT), (2u8, "string", crate::run::SOURCES_STRING)] {
        for k in 0..count {
            for v in &vals {
                passes.push(format!("{{\"lane\":\"{}\",\"src\":{},\"val\":{},\"sinks\":{}}}", name, k, v, pass(lane, k, *v)));
            }
        }
    }
    println!("[{}]", passes.join(","));
}

pub fn entry() {
    let args: Vec<String> = std::env::args().collect();
    let flows = if args.len() >= 3 && args[1] == "-flows" { Some(args[2].clone()) } else { None };
    let t = std::thread::Builder::new().stack_size(256 << 20).spawn(move || run_all(flows)).unwrap();
    t.join().unwrap();
}
`

const rustCargo = `[package]
name = "scalebench"
version = "0.0.0"
edition = "2024"
publish = false

[[bin]]
name = "scalebench"
path = "main.rs"

[profile.dev]
opt-level = 0
debug = 1
incremental = false
panic = "unwind"
`

// rustFile is the name of unit file f ("u0000.rs"), its module is the name without the extension.
func rustFile(f int) string { return fmt.Sprintf("u%04d.rs", f) }
func rustMod(f int) string  { return fmt.Sprintf("u%04d", f) }

// rustUnitFile is the file of unit i (0-based) at -per-file U units.
func rustUnitFile(i, perFile int) int { return i / perFile }

// rustFiles is how many unit files n units make.
func rustFiles(n, perFile int) int { return (n + perFile - 1) / perFile }

// rustUses is the `use` line of a unit file: what the lanes of the program call from bench.
func rustUses(lanes []Lane) string {
	var names []string
	for _, l := range lanes {
		names = append(names, l.Sink, l.Source)
	}
	return "use crate::bench::{" + strings.Join(names, ", ") + "};"
}

// rustSupport are the files every Rust program has besides the unit files: bench.rs, main.rs (with the mod lines) and Cargo.toml.
func rustSupport(files int) []Source {
	var mods []string
	for f := 0; f < files; f++ {
		mods = append(mods, rustMod(f))
	}
	return rustSupportMods(mods)
}

// rustSupportMods is rustSupport for the named top-level modules.
func rustSupportMods(mods []string) []Source {
	var main strings.Builder
	main.WriteString("#![allow(dead_code)]\n\nmod bench;\nmod run;\n")
	for _, m := range mods {
		fmt.Fprintf(&main, "mod %s;\n", m)
	}
	main.WriteString("\nfn main() {\n    bench::entry();\n}\n")
	return []Source{{"bench.rs", []byte(rustBench)}, {"main.rs", []byte(main.String())}, {"Cargo.toml", []byte(rustCargo)}}
}

// rustRun is run.rs: run_int and run_string call the entry units (calls are `crate::uXXXX::name();`), and the number of source ids of
// each lane. A lane that is not generated has no sources and an empty run.
func rustRun(calls map[string][]string, sources map[string]int) Source {
	var b strings.Builder
	fmt.Fprintf(&b, "pub const SOURCES_INT: i64 = %d;\npub const SOURCES_STRING: i64 = %d;\n", sources["int"], sources["string"])
	for _, lane := range []string{"int", "string"} {
		fmt.Fprintf(&b, "\npub fn run_%s() {\n", lane)
		for _, c := range calls[lane] {
			fmt.Fprintf(&b, "    %s;\n", c)
		}
		b.WriteString("}\n")
	}
	return Source{"run.rs", []byte(b.String())}
}
