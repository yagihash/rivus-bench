use crate::rt::{p, sink, sink_string, source, source_string};

// depth--elfld-1: for each type a flow function and its control, which differs from it in one line.

struct Lv1Int {
    a: i64,
    b: i64,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let mut xs = vec![Lv1Int { a: 20, b: 30 }, Lv1Int { a: 20, b: 30 }];
    xs[0].a = source();
    sink(xs[0].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:17:15 ctrl_int");
    let mut xs = vec![Lv1Int { a: 20, b: 30 }, Lv1Int { a: 20, b: 30 }];
    xs[0].a = source();
    sink(xs[0].b.clone());
}

struct Lv1String {
    a: String,
    b: String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:29:15 flow_string");
    let mut xs = vec![Lv1String { a: "c20".to_string(), b: "c30".to_string() }, Lv1String { a: "c20".to_string(), b: "c30".to_string() }];
    xs[0].a = source_string();
    sink_string(xs[0].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:36:15 ctrl_string");
    let mut xs = vec![Lv1String { a: "c20".to_string(), b: "c30".to_string() }, Lv1String { a: "c20".to_string(), b: "c30".to_string() }];
    xs[0].a = source_string();
    sink_string(xs[0].b.clone());
}
