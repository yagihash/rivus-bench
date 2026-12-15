use crate::rt::{p, sink, sink_string, source, source_string};

// lookup--scan: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let es = vec![("a", source()), ("b", 20)];
    let mut out = 30;
    for e in &es {
        if e.0 == "a" {
            out = e.1.clone();
        }
    }
    sink(out);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:17:15 ctrl_int");
    let es = vec![("a", source()), ("b", 20)];
    let mut out = 30;
    for e in &es {
        if e.0 == "b" {
            out = e.1.clone();
        }
    }
    sink(out);
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:29:15 flow_string");
    let es = vec![("a", source_string()), ("b", "c20".to_string())];
    let mut out = "c30".to_string();
    for e in &es {
        if e.0 == "a" {
            out = e.1.clone();
        }
    }
    sink_string(out);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:41:15 ctrl_string");
    let es = vec![("a", source_string()), ("b", "c20".to_string())];
    let mut out = "c30".to_string();
    for e in &es {
        if e.0 == "b" {
            out = e.1.clone();
        }
    }
    sink_string(out);
}
