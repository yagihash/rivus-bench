use crate::rt::{p, sink, sink_string, source, source_string};

// lookup--pred-find: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let q = source();
    let es = vec![(20, q.clone()), (30, 20)];
    let hit = es.iter().find(|e| {
        let _a = p("fixture.rs:9:30 closure");
        e.0 != q
    }).unwrap();
    sink(hit.1.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:16:15 ctrl_int");
    let q = source();
    let es = vec![(20, 30), (30, 20)];
    let hit = es.iter().find(|e| {
        let _a = p("fixture.rs:20:30 closure");
        e.0 != q
    }).unwrap();
    sink(hit.1.clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:27:15 flow_string");
    let q = source_string();
    let es = vec![("c20".to_string(), q.clone()), ("c30".to_string(), "c20".to_string())];
    let hit = es.iter().find(|e| {
        let _a = p("fixture.rs:31:30 closure");
        e.0 != q
    }).unwrap();
    sink_string(hit.1.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:38:15 ctrl_string");
    let q = source_string();
    let es = vec![("c20".to_string(), "c30".to_string()), ("c30".to_string(), "c20".to_string())];
    let hit = es.iter().find(|e| {
        let _a = p("fixture.rs:42:30 closure");
        e.0 != q
    }).unwrap();
    sink_string(hit.1.clone());
}
