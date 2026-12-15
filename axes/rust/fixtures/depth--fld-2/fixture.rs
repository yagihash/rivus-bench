use crate::rt::{p, sink, sink_string, source, source_string};

// depth--fld-2: for each type a flow function and its control, which differs from it in one line.

struct Lv1Int {
    a: i64,
    b: i64,
}

struct Lv2Int {
    x: Lv1Int,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let mut o = Lv2Int { x: Lv1Int { a: 20, b: 30 } };
    o.x.a = source();
    sink(o.x.a);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:21:15 ctrl_int");
    let mut o = Lv2Int { x: Lv1Int { a: 20, b: 30 } };
    o.x.a = source();
    sink(o.x.b);
}

struct Lv1String {
    a: String,
    b: String,
}

struct Lv2String {
    x: Lv1String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:37:15 flow_string");
    let mut o = Lv2String { x: Lv1String { a: "c20".to_string(), b: "c30".to_string() } };
    o.x.a = source_string();
    sink_string(o.x.a);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:44:15 ctrl_string");
    let mut o = Lv2String { x: Lv1String { a: "c20".to_string(), b: "c30".to_string() } };
    o.x.a = source_string();
    sink_string(o.x.b);
}
