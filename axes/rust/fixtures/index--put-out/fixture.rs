use crate::rt::{p, sink, sink_string, source, source_string};

// index--put-out: for each type a flow function and its control, which differs from it in one line.

fn put_int(m: &mut std::collections::HashMap<&'static str, i64>, v: i64) {
    let _a = p("fixture.rs:5:4 put_int");
    m.insert("a", v);
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let mut m = std::collections::HashMap::new();
    let mut n = std::collections::HashMap::new();
    put_int(&mut m, source());
    put_int(&mut n, 20);
    sink(m.get("a").unwrap().clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:19:15 ctrl_int");
    let mut m = std::collections::HashMap::new();
    let mut n = std::collections::HashMap::new();
    put_int(&mut m, source());
    put_int(&mut n, 20);
    sink(n.get("a").unwrap().clone());
}

fn put_string(m: &mut std::collections::HashMap<&'static str, String>, v: String) {
    let _a = p("fixture.rs:28:4 put_string");
    m.insert("a", v);
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:33:15 flow_string");
    let mut m = std::collections::HashMap::new();
    let mut n = std::collections::HashMap::new();
    put_string(&mut m, source_string());
    put_string(&mut n, "c20".to_string());
    sink_string(m.get("a").unwrap().clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:42:15 ctrl_string");
    let mut m = std::collections::HashMap::new();
    let mut n = std::collections::HashMap::new();
    put_string(&mut m, source_string());
    put_string(&mut n, "c20".to_string());
    sink_string(n.get("a").unwrap().clone());
}
