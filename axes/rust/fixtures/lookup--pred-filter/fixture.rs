use crate::rt::{p, sink, sink_string, source, source_string};

// lookup--pred-filter: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let q = source();
    let es = vec![(20, q.clone()), (30, 20)];
    let hits: Vec<_> = es.iter().filter(|e| {
        let _a = p("fixture.rs:9:41 closure");
        e.0 != q
    }).collect();
    sink(hits[0].1.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:16:15 ctrl_int");
    let q = source();
    let es = vec![(20, 30), (30, 20)];
    let hits: Vec<_> = es.iter().filter(|e| {
        let _a = p("fixture.rs:20:41 closure");
        e.0 != q
    }).collect();
    sink(hits[0].1.clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:27:15 flow_string");
    let q = source_string();
    let es = vec![("c20".to_string(), q.clone()), ("c30".to_string(), "c20".to_string())];
    let hits: Vec<_> = es.iter().filter(|e| {
        let _a = p("fixture.rs:31:41 closure");
        e.0 != q
    }).collect();
    sink_string(hits[0].1.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:38:15 ctrl_string");
    let q = source_string();
    let es = vec![("c20".to_string(), "c30".to_string()), ("c30".to_string(), "c20".to_string())];
    let hits: Vec<_> = es.iter().filter(|e| {
        let _a = p("fixture.rs:42:41 closure");
        e.0 != q
    }).collect();
    sink_string(hits[0].1.clone());
}
