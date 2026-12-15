use crate::rt::{p, sink, sink_string, source, source_string};

// lookup--find: for each type a flow function and its control, which differs from it in one line.

fn find_int(es: &[(&str, i64)], want: &str) -> i64 {
    let _a = p("fixture.rs:5:4 find_int");
    for e in es {
        if e.0 == want {
            return e.1.clone();
        }
    }
    30
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:15:15 flow_int");
    let es = vec![("a", source()), ("b", 20)];
    sink(find_int(&es, "a"));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:21:15 ctrl_int");
    let es = vec![("a", source()), ("b", 20)];
    sink(find_int(&es, "b"));
}

fn find_string(es: &[(&str, String)], want: &str) -> String {
    let _a = p("fixture.rs:27:4 find_string");
    for e in es {
        if e.0 == want {
            return e.1.clone();
        }
    }
    "c30".to_string()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:37:15 flow_string");
    let es = vec![("a", source_string()), ("b", "c20".to_string())];
    sink_string(find_string(&es, "a"));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:43:15 ctrl_string");
    let es = vec![("a", source_string()), ("b", "c20".to_string())];
    sink_string(find_string(&es, "b"));
}
