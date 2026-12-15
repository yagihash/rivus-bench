use crate::rt::{p, sink, sink_string, source, source_string};

macro_rules! impl_dup {
    ($c:ident) => {
        impl $c {
            fn dup(&self) -> $c {
                let _a = p("fixture.rs:6:16 dup");
                $c { v: self.v.clone(), w: self.w.clone() }
            }
        }
    };
}

// copy--macro-item: for each unit a flow function and its control, which differs from it in one line.

struct CellInt {
    v: i64,
    w: i64,
}

impl_dup!(CellInt);

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:23:15 flow_int");
    let c = CellInt { v: source(), w: 20 };
    let d = c.dup();
    sink(d.v);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:30:15 ctrl_int");
    let c = CellInt { v: source(), w: 20 };
    let d = c.dup();
    sink(d.w);
}

struct CellString {
    v: String,
    w: String,
}

impl_dup!(CellString);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:44:15 flow_string");
    let c = CellString { v: source_string(), w: "c20".to_string() };
    let d = c.dup();
    sink_string(d.v);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:51:15 ctrl_string");
    let c = CellString { v: source_string(), w: "c20".to_string() };
    let d = c.dup();
    sink_string(d.w);
}
