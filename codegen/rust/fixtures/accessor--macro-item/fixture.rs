use crate::rt::{p, sink, sink_string, source, source_string};

macro_rules! impl_get {
    ($c:ident, $get:ident, $f:ident, $t:ty) => {
        impl $c {
            fn $get(&self) -> $t {
                self.$f.clone()
            }
        }
    };
}

// accessor--macro-item: for each unit a flow function and its control, which differs from it in one line.

struct CellInt {
    v: i64,
    w: i64,
}

impl_get!(CellInt, get_v, v, i64);
impl_get!(CellInt, get_w, w, i64);

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:23:15 flow_int");
    let c = CellInt { v: source(), w: 20 };
    sink(c.get_v());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:29:15 ctrl_int");
    let c = CellInt { v: source(), w: 20 };
    sink(c.get_w());
}

struct CellString {
    v: String,
    w: String,
}

impl_get!(CellString, get_v, v, String);
impl_get!(CellString, get_w, w, String);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:43:15 flow_string");
    let c = CellString { v: source_string(), w: "c20".to_string() };
    sink_string(c.get_v());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:49:15 ctrl_string");
    let c = CellString { v: source_string(), w: "c20".to_string() };
    sink_string(c.get_w());
}
