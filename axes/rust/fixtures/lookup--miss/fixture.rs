use crate::rt::{p, sink, sink_string, source, source_string};

// lookup--miss: for each type a flow function and its control, which differs from it in one line.

fn lookup_int(es: &[(&str, i64)], want: &str) -> Option<i64> {
    let _a = p("fixture.rs:5:4 lookup_int");
    for e in es {
        if e.0 == want {
            return Some(e.1.clone());
        }
    }
    None
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:15:15 flow_int");
    let es = vec![("a", source())];
    let v = match lookup_int(&es, "a") {
        Some(v) => v,
        None => 20,
    };
    sink(v);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:25:15 ctrl_int");
    let es = vec![("a", source())];
    let v = match lookup_int(&es, "z") {
        Some(v) => v,
        None => 20,
    };
    sink(v);
}

fn lookup_string(es: &[(&str, String)], want: &str) -> Option<String> {
    let _a = p("fixture.rs:35:4 lookup_string");
    for e in es {
        if e.0 == want {
            return Some(e.1.clone());
        }
    }
    None
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:45:15 flow_string");
    let es = vec![("a", source_string())];
    let v = match lookup_string(&es, "a") {
        Some(v) => v,
        None => "c20".to_string(),
    };
    sink_string(v);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:55:15 ctrl_string");
    let es = vec![("a", source_string())];
    let v = match lookup_string(&es, "z") {
        Some(v) => v,
        None => "c20".to_string(),
    };
    sink_string(v);
}
