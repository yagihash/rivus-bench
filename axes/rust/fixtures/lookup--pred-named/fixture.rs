use crate::rt::{p, sink, sink_string, source, source_string};

// lookup--pred-named: for each type a flow function and its control, which differs from it in one line.

fn differs_int(k: &i64, q: &i64) -> bool {
    let _a = p("fixture.rs:5:4 differs_int");
    k != q
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let q = source();
    let es = vec![(20, q.clone()), (30, 20)];
    let hit = es.iter().find(|e| {
        let _a = p("fixture.rs:14:30 closure");
        differs_int(&e.0, &q)
    }).unwrap();
    sink(hit.1.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:21:15 ctrl_int");
    let q = source();
    let es = vec![(20, 30), (30, 20)];
    let hit = es.iter().find(|e| {
        let _a = p("fixture.rs:25:30 closure");
        differs_int(&e.0, &q)
    }).unwrap();
    sink(hit.1.clone());
}

fn differs_string(k: &String, q: &String) -> bool {
    let _a = p("fixture.rs:32:4 differs_string");
    k != q
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:37:15 flow_string");
    let q = source_string();
    let es = vec![("c20".to_string(), q.clone()), ("c30".to_string(), "c20".to_string())];
    let hit = es.iter().find(|e| {
        let _a = p("fixture.rs:41:30 closure");
        differs_string(&e.0, &q)
    }).unwrap();
    sink_string(hit.1.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:48:15 ctrl_string");
    let q = source_string();
    let es = vec![("c20".to_string(), "c30".to_string()), ("c30".to_string(), "c20".to_string())];
    let hit = es.iter().find(|e| {
        let _a = p("fixture.rs:52:30 closure");
        differs_string(&e.0, &q)
    }).unwrap();
    sink_string(hit.1.clone());
}
