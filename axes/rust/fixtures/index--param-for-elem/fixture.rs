use crate::rt::{p, sink, sink_string, source, source_string};

// index--param-for-elem: for each type a flow function and its control, which differs from it in one line.

fn for_el_int(es: &[i64]) -> i64 {
    let _a = p("fixture.rs:5:4 for_el_int");
    for e in es {
        return e.clone();
    }
    30
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:13:15 flow_int");
    sink(for_el_int(&[source(), 20]));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:18:15 ctrl_int");
    sink(for_el_int(&[20, source()]));
}

fn for_el_string(es: &[String]) -> String {
    let _a = p("fixture.rs:23:4 for_el_string");
    for e in es {
        return e.clone();
    }
    "c30".to_string()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:31:15 flow_string");
    sink_string(for_el_string(&[source_string(), "c20".to_string()]));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:36:15 ctrl_string");
    sink_string(for_el_string(&["c20".to_string(), source_string()]));
}
