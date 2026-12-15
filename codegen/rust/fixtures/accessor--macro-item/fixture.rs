use crate::rt::{p, sink, sink_string, source, source_string};

// accessor--macro-item: for each unit a flow function and its control, which differs from it in one line.

macro_rules! impl_get {
    ($c:ident, $t:ty) => {
        impl $c {
            fn get_v(&self) -> $t {
                let _a = p("fixture.rs:8:16 get_v");
                self.v.clone()
            }

            fn get_w(&self) -> $t {
                let _a = p("fixture.rs:13:16 get_w");
                self.w.clone()
            }
        }
    };
}

struct CellInt {
    v: i64,
    w: i64,
}

impl_get!(CellInt, i64);

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:28:15 flow_int");
    let c = CellInt { v: source(), w: 20 };
    sink(c.get_v());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:34:15 ctrl_int");
    let c = CellInt { v: source(), w: 20 };
    sink(c.get_w());
}

struct CellString {
    v: String,
    w: String,
}

impl_get!(CellString, String);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:47:15 flow_string");
    let c = CellString { v: source_string(), w: "c20".to_string() };
    sink_string(c.get_v());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:53:15 ctrl_string");
    let c = CellString { v: source_string(), w: "c20".to_string() };
    sink_string(c.get_w());
}
