use crate::rt::{p, sink, sink_string, source, source_string};

// index--param-get-elem: for each type a flow function and its control, which differs from it in one line.

fn get_el_int(es: &[i64]) -> i64 {
    let _a = p("fixture.rs:5:4 get_el_int");
    if let Some(e) = es.get(0) {
        return e.clone();
    }
    30
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:13:15 flow_int");
    sink(get_el_int(&[source(), 20]));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:18:15 ctrl_int");
    sink(get_el_int(&[20, source()]));
}

fn get_el_string(es: &[String]) -> String {
    let _a = p("fixture.rs:23:4 get_el_string");
    if let Some(e) = es.get(0) {
        return e.clone();
    }
    "c30".to_string()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:31:15 flow_string");
    sink_string(get_el_string(&[source_string(), "c20".to_string()]));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:36:15 ctrl_string");
    sink_string(get_el_string(&["c20".to_string(), source_string()]));
}
