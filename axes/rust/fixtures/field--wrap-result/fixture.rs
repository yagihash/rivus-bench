use crate::rt::{p, sink, sink_string, source, source_string};

// field--wrap-result: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

fn try_int(e: &ItmInt) -> Result<&ItmInt, String> {
    let _a = p("fixture.rs:10:4 try_int");
    Ok(e)
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:15:15 flow_int");
    let xs = vec![ItmInt { a: source(), b: 20 }];
    if let Ok(e) = try_int(&xs[0]) {
        sink(e.a.clone());
    }
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:23:15 ctrl_int");
    let xs = vec![ItmInt { a: source(), b: 20 }];
    if let Ok(e) = try_int(&xs[0]) {
        sink(e.b.clone());
    }
}

struct ItmString {
    a: String,
    b: String,
}

fn try_string(e: &ItmString) -> Result<&ItmString, String> {
    let _a = p("fixture.rs:36:4 try_string");
    Ok(e)
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:41:15 flow_string");
    let xs = vec![ItmString { a: source_string(), b: "c20".to_string() }];
    if let Ok(e) = try_string(&xs[0]) {
        sink_string(e.a.clone());
    }
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:49:15 ctrl_string");
    let xs = vec![ItmString { a: source_string(), b: "c20".to_string() }];
    if let Ok(e) = try_string(&xs[0]) {
        sink_string(e.b.clone());
    }
}
