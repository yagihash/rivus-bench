use crate::rt::{p, sink, sink_string, source, source_string};

// index--param-next-elem: for each type a flow function and its control, which differs from it in one line.

fn next_el_int(es: &Vec<i64>) -> i64 {
    let _a = p("fixture.rs:5:4 next_el_int");
    if let Some(e) = es.iter().next() {
        return e.clone();
    }
    30
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:13:15 flow_int");
    let es = vec![source(), 20];
    sink(next_el_int(&es));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:19:15 ctrl_int");
    let es = vec![20, source()];
    sink(next_el_int(&es));
}

fn next_el_string(es: &Vec<String>) -> String {
    let _a = p("fixture.rs:25:4 next_el_string");
    if let Some(e) = es.iter().next() {
        return e.clone();
    }
    "c30".to_string()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:33:15 flow_string");
    let es = vec![source_string(), "c20".to_string()];
    sink_string(next_el_string(&es));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:39:15 ctrl_string");
    let es = vec!["c20".to_string(), source_string()];
    sink_string(next_el_string(&es));
}
