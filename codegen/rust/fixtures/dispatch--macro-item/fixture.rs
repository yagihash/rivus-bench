use crate::rt::{p, sink, sink_string, source, source_string};

// dispatch--macro-item: for each unit a flow function and its control, which differs from it in one line.

macro_rules! def_get {
    ($f:ident, $a:ident, $b:ident, $c:ty, $t:ty) => {
        fn $f(c: $c, name: &str) -> $t {
            let _a = p("fixture.rs:7:9 get");
            match name {
                "alpha" => $a(c),
                "beta" => $b(c),
                _ => panic!("no such name"),
            }
        }
    };
}

struct CellInt {
    alpha: i64,
    beta: i64,
}

fn alpha_int(c: CellInt) -> i64 {
    let _a = p("fixture.rs:23:4 alpha_int");
    c.alpha
}

fn beta_int(c: CellInt) -> i64 {
    let _a = p("fixture.rs:28:4 beta_int");
    c.beta
}

def_get!(get_int, alpha_int, beta_int, CellInt, i64);

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:35:15 flow_int");
    let c = CellInt { alpha: source(), beta: 20 };
    sink(get_int(c, "alpha"));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:41:15 ctrl_int");
    let c = CellInt { alpha: source(), beta: 20 };
    sink(get_int(c, "beta"));
}

struct CellString {
    alpha: String,
    beta: String,
}

fn alpha_string(c: CellString) -> String {
    let _a = p("fixture.rs:52:4 alpha_string");
    c.alpha
}

fn beta_string(c: CellString) -> String {
    let _a = p("fixture.rs:57:4 beta_string");
    c.beta
}

def_get!(get_string, alpha_string, beta_string, CellString, String);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:64:15 flow_string");
    let c = CellString { alpha: source_string(), beta: "c20".to_string() };
    sink_string(get_string(c, "alpha"));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:70:15 ctrl_string");
    let c = CellString { alpha: source_string(), beta: "c20".to_string() };
    sink_string(get_string(c, "beta"));
}
