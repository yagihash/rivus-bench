use crate::rt::{p, sink, sink_string, source, source_string};

// depth--elfld-2: for each type a flow function and its control, which differs from it in one line.

struct Lv1Int {
    a: i64,
    b: i64,
}

struct Lv2Int {
    x: Lv1Int,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let mut xs = vec![Lv2Int { x: Lv1Int { a: 20, b: 30 } }, Lv2Int { x: Lv1Int { a: 20, b: 30 } }];
    xs[0].x.a = source();
    sink(xs[0].x.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:21:15 ctrl_int");
    let mut xs = vec![Lv2Int { x: Lv1Int { a: 20, b: 30 } }, Lv2Int { x: Lv1Int { a: 20, b: 30 } }];
    xs[0].x.a = source();
    sink(xs[0].x.b.clone());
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
    let mut xs = vec![Lv2String { x: Lv1String { a: "c20".to_string(), b: "c30".to_string() } }, Lv2String { x: Lv1String { a: "c20".to_string(), b: "c30".to_string() } }];
    xs[0].x.a = source_string();
    sink_string(xs[0].x.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:44:15 ctrl_string");
    let mut xs = vec![Lv2String { x: Lv1String { a: "c20".to_string(), b: "c30".to_string() } }, Lv2String { x: Lv1String { a: "c20".to_string(), b: "c30".to_string() } }];
    xs[0].x.a = source_string();
    sink_string(xs[0].x.b.clone());
}
