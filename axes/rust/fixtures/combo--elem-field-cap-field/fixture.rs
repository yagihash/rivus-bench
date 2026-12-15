use crate::rt::{p, sink, sink_string, source, source_string};

// combo--elem-field-cap-field: for each type a flow function and its control, which differs from it in one line.

struct CvInt {
    a: i64,
    b: i64,
}

struct HoldInt {
    f: Box<dyn Fn() -> i64>,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let c = CvInt { a: source(), b: 20 };
    let hs = vec![HoldInt {
        f: Box::new(move || {
            let _a = p("fixture.rs:18:26 closure");
            c.a.clone()
        }),
    }];
    sink((hs[0].f)());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:26:15 ctrl_int");
    let c = CvInt { a: source(), b: 20 };
    let hs = vec![HoldInt {
        f: Box::new(move || {
            let _a = p("fixture.rs:30:26 closure");
            c.b.clone()
        }),
    }];
    sink((hs[0].f)());
}

struct CvString {
    a: String,
    b: String,
}

struct HoldString {
    f: Box<dyn Fn() -> String>,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:47:15 flow_string");
    let c = CvString { a: source_string(), b: "c20".to_string() };
    let hs = vec![HoldString {
        f: Box::new(move || {
            let _a = p("fixture.rs:51:26 closure");
            c.a.clone()
        }),
    }];
    sink_string((hs[0].f)());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:59:15 ctrl_string");
    let c = CvString { a: source_string(), b: "c20".to_string() };
    let hs = vec![HoldString {
        f: Box::new(move || {
            let _a = p("fixture.rs:63:26 closure");
            c.b.clone()
        }),
    }];
    sink_string((hs[0].f)());
}
