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
    for h in &hs {
        sink((h.f)());
    }
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:28:15 ctrl_int");
    let c = CvInt { a: source(), b: 20 };
    let hs = vec![HoldInt {
        f: Box::new(move || {
            let _a = p("fixture.rs:32:26 closure");
            c.b.clone()
        }),
    }];
    for h in &hs {
        sink((h.f)());
    }
}

struct CvString {
    a: String,
    b: String,
}

struct HoldString {
    f: Box<dyn Fn() -> String>,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:51:15 flow_string");
    let c = CvString { a: source_string(), b: "c20".to_string() };
    let hs = vec![HoldString {
        f: Box::new(move || {
            let _a = p("fixture.rs:55:26 closure");
            c.a.clone()
        }),
    }];
    for h in &hs {
        sink_string((h.f)());
    }
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:65:15 ctrl_string");
    let c = CvString { a: source_string(), b: "c20".to_string() };
    let hs = vec![HoldString {
        f: Box::new(move || {
            let _a = p("fixture.rs:69:26 closure");
            c.b.clone()
        }),
    }];
    for h in &hs {
        sink_string((h.f)());
    }
}
