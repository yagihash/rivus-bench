use crate::rt::{p, sink, sink_string, source, source_string};

macro_rules! impl_show {
    ($c:ident) => {
        impl std::fmt::Display for $c {
            fn fmt(&self, f: &mut std::fmt::Formatter) -> std::fmt::Result {
                let _a = p("fixture.rs:6:16 fmt");
                write!(f, "v={}", self.v)
            }
        }
    };
}

// format--macro-item: for each unit a flow function and its control, which differs from it in one line.

struct CellInt {
    v: i64,
}

impl_show!(CellInt);

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:22:15 flow_int");
    let a = source();
    let b = 20;
    let c = CellInt { v: a };
    let s = format!("{}", c);
    let out = s[2..].parse::<i64>().unwrap();
    sink(out);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:32:15 ctrl_int");
    let a = source();
    let b = 20;
    let c = CellInt { v: b };
    let s = format!("{}", c);
    let out = s[2..].parse::<i64>().unwrap();
    sink(out);
}

struct CellString {
    v: String,
}

impl_show!(CellString);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:48:15 flow_string");
    let a = source_string();
    let b = "c20".to_string();
    let c = CellString { v: a };
    let s = format!("{}", c);
    let out = s[2..].parse::<String>().unwrap();
    sink_string(out);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:58:15 ctrl_string");
    let a = source_string();
    let b = "c20".to_string();
    let c = CellString { v: b };
    let s = format!("{}", c);
    let out = s[2..].parse::<String>().unwrap();
    sink_string(out);
}
