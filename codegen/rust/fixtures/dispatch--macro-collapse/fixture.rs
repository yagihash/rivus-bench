use crate::rt::{p, sink, sink_string, source, source_string};

// dispatch--macro-collapse: for each unit a flow function and its control, which differs from it in one line.

struct CellInt {
    alpha: i64,
    beta: i64,
}

fn alpha_int(c: CellInt) -> i64 {
    let _a = p("fixture.rs:10:4 alpha_int");
    c.alpha
}

fn beta_int(c: CellInt) -> i64 {
    let _a = p("fixture.rs:15:4 beta_int");
    c.beta
}

#[collapse_debuginfo(yes)]
macro_rules! get_int {
    ($c:expr, $name:expr) => {
        match $name {
            "alpha" => alpha_int($c),
            "beta" => beta_int($c),
            _ => panic!("no such name"),
        }
    };
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:31:15 flow_int");
    let c = CellInt { alpha: source(), beta: 20 };
    sink(get_int!(c, "alpha"));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:37:15 ctrl_int");
    let c = CellInt { alpha: source(), beta: 20 };
    sink(get_int!(c, "beta"));
}

struct CellString {
    alpha: String,
    beta: String,
}

fn alpha_string(c: CellString) -> String {
    let _a = p("fixture.rs:48:4 alpha_string");
    c.alpha
}

fn beta_string(c: CellString) -> String {
    let _a = p("fixture.rs:53:4 beta_string");
    c.beta
}

#[collapse_debuginfo(yes)]
macro_rules! get_string {
    ($c:expr, $name:expr) => {
        match $name {
            "alpha" => alpha_string($c),
            "beta" => beta_string($c),
            _ => panic!("no such name"),
        }
    };
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:69:15 flow_string");
    let c = CellString { alpha: source_string(), beta: "c20".to_string() };
    sink_string(get_string!(c, "alpha"));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:75:15 ctrl_string");
    let c = CellString { alpha: source_string(), beta: "c20".to_string() };
    sink_string(get_string!(c, "beta"));
}
