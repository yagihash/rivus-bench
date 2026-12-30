use crate::rt::{p, sink, sink_string, source, source_string};

// origin--hold-map: for each type a flow function and two controls, each of which differs from it in one line.

struct CInt<'a> {
    m: &'a mut std::collections::HashMap<&'static str, i64>,
}

fn mk_int<'a>(m: &'a mut std::collections::HashMap<&'static str, i64>) -> CInt<'a> {
    let _a = p("fixture.rs:9:4 mk_int");
    CInt { m }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let mut m = std::collections::HashMap::from([("a", 30)]);
    let m2 = std::collections::HashMap::from([("a", 30)]);
    let s = source();
    let k = 20;
    let c = mk_int(&mut m);
    c.m.insert("a", s);
    sink(m["a"].clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:25:15 ctrl_int");
    let mut m = std::collections::HashMap::from([("a", 30)]);
    let m2 = std::collections::HashMap::from([("a", 30)]);
    let s = source();
    let k = 20;
    let c = mk_int(&mut m);
    c.m.insert("a", s);
    sink(m2["a"].clone());
}

pub(crate) fn ctrl2_int() {
    let _a = p("fixture.rs:36:15 ctrl2_int");
    let mut m = std::collections::HashMap::from([("a", 30)]);
    let m2 = std::collections::HashMap::from([("a", 30)]);
    let s = source();
    let k = 20;
    let c = mk_int(&mut m);
    c.m.insert("a", k);
    sink(m["a"].clone());
}

struct CString<'a> {
    m: &'a mut std::collections::HashMap<&'static str, String>,
}

fn mk_string<'a>(m: &'a mut std::collections::HashMap<&'static str, String>) -> CString<'a> {
    let _a = p("fixture.rs:51:4 mk_string");
    CString { m }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:56:15 flow_string");
    let mut m = std::collections::HashMap::from([("a", "c30".to_string())]);
    let m2 = std::collections::HashMap::from([("a", "c30".to_string())]);
    let s = source_string();
    let k = "c20".to_string();
    let c = mk_string(&mut m);
    c.m.insert("a", s);
    sink_string(m["a"].clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:67:15 ctrl_string");
    let mut m = std::collections::HashMap::from([("a", "c30".to_string())]);
    let m2 = std::collections::HashMap::from([("a", "c30".to_string())]);
    let s = source_string();
    let k = "c20".to_string();
    let c = mk_string(&mut m);
    c.m.insert("a", s);
    sink_string(m2["a"].clone());
}

pub(crate) fn ctrl2_string() {
    let _a = p("fixture.rs:78:15 ctrl2_string");
    let mut m = std::collections::HashMap::from([("a", "c30".to_string())]);
    let m2 = std::collections::HashMap::from([("a", "c30".to_string())]);
    let s = source_string();
    let k = "c20".to_string();
    let c = mk_string(&mut m);
    c.m.insert("a", k);
    sink_string(m["a"].clone());
}
