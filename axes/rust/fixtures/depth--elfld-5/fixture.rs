use crate::rt::{p, sink, sink_string, source, source_string};

// depth--elfld-5: for each type a flow function and its control, which differs from it in one line.

struct Lv1Int {
    a: i64,
    b: i64,
}

struct Lv2Int {
    x: Lv1Int,
}

struct Lv3Int {
    x: Lv2Int,
}

struct Lv4Int {
    x: Lv3Int,
}

struct Lv5Int {
    x: Lv4Int,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:26:15 flow_int");
    let mut xs = vec![Lv5Int { x: Lv4Int { x: Lv3Int { x: Lv2Int { x: Lv1Int { a: 20, b: 30 } } } } }, Lv5Int { x: Lv4Int { x: Lv3Int { x: Lv2Int { x: Lv1Int { a: 20, b: 30 } } } } }];
    xs[0].x.x.x.x.a = source();
    sink(xs[0].x.x.x.x.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:33:15 ctrl_int");
    let mut xs = vec![Lv5Int { x: Lv4Int { x: Lv3Int { x: Lv2Int { x: Lv1Int { a: 20, b: 30 } } } } }, Lv5Int { x: Lv4Int { x: Lv3Int { x: Lv2Int { x: Lv1Int { a: 20, b: 30 } } } } }];
    xs[0].x.x.x.x.a = source();
    sink(xs[0].x.x.x.x.b.clone());
}

struct Lv1String {
    a: String,
    b: String,
}

struct Lv2String {
    x: Lv1String,
}

struct Lv3String {
    x: Lv2String,
}

struct Lv4String {
    x: Lv3String,
}

struct Lv5String {
    x: Lv4String,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:61:15 flow_string");
    let mut xs = vec![Lv5String { x: Lv4String { x: Lv3String { x: Lv2String { x: Lv1String { a: "c20".to_string(), b: "c30".to_string() } } } } }, Lv5String { x: Lv4String { x: Lv3String { x: Lv2String { x: Lv1String { a: "c20".to_string(), b: "c30".to_string() } } } } }];
    xs[0].x.x.x.x.a = source_string();
    sink_string(xs[0].x.x.x.x.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:68:15 ctrl_string");
    let mut xs = vec![Lv5String { x: Lv4String { x: Lv3String { x: Lv2String { x: Lv1String { a: "c20".to_string(), b: "c30".to_string() } } } } }, Lv5String { x: Lv4String { x: Lv3String { x: Lv2String { x: Lv1String { a: "c20".to_string(), b: "c30".to_string() } } } } }];
    xs[0].x.x.x.x.a = source_string();
    sink_string(xs[0].x.x.x.x.b.clone());
}
