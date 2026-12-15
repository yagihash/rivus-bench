use crate::rt::{p, sink, sink_string, source, source_string};

// accessor--macro-item: for each unit a flow function and its control, which differs from it in one line.

struct CellInt {
    v: i64,
    w: i64,
}

macro_rules! impl_get_int {
    ($c:ident) => {
        impl $c {
            fn get_v(&self) -> i64 {
                let _a = p("fixture.rs:13:16 get_v");
                self.v.clone()
            }

            fn get_w(&self) -> i64 {
                let _a = p("fixture.rs:18:16 get_w");
                self.w.clone()
            }
        }
    };
}

impl_get_int!(CellInt);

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

macro_rules! impl_get_string {
    ($c:ident) => {
        impl $c {
            fn get_v(&self) -> String {
                let _a = p("fixture.rs:48:16 get_v");
                self.v.clone()
            }

            fn get_w(&self) -> String {
                let _a = p("fixture.rs:53:16 get_w");
                self.w.clone()
            }
        }
    };
}

impl_get_string!(CellString);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:63:15 flow_string");
    let c = CellString { v: source_string(), w: "c20".to_string() };
    sink_string(c.get_v());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:69:15 ctrl_string");
    let c = CellString { v: source_string(), w: "c20".to_string() };
    sink_string(c.get_w());
}
