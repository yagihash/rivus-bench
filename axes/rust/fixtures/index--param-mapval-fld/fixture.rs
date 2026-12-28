use crate::rt::{p, sink, sink_string, source, source_string};

// index--param-mapval-fld: for each type a flow function and its control, which differs from it in one line.

struct ItmInt {
    a: i64,
    b: i64,
}

fn map_val_int(m: &std::collections::BTreeMap<&str, ItmInt>, _n: &std::collections::BTreeMap<&str, ItmInt>) -> i64 {
    let _a = p("fixture.rs:10:4 map_val_int");
    if let Some(v) = m.values().next() {
        return v.a.clone();
    }
    30
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:18:15 flow_int");
    let m = std::collections::BTreeMap::from([("x", ItmInt { a: source(), b: 20 })]);
    let n = std::collections::BTreeMap::from([("y", ItmInt { a: 30, b: 20 })]);
    sink(map_val_int(&m, &n));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:25:15 ctrl_int");
    let m = std::collections::BTreeMap::from([("x", ItmInt { a: 20, b: source() })]);
    let n = std::collections::BTreeMap::from([("y", ItmInt { a: 30, b: 20 })]);
    sink(map_val_int(&m, &n));
}

struct ItmString {
    a: String,
    b: String,
}

fn map_val_string(m: &std::collections::BTreeMap<&str, ItmString>, _n: &std::collections::BTreeMap<&str, ItmString>) -> String {
    let _a = p("fixture.rs:37:4 map_val_string");
    if let Some(v) = m.values().next() {
        return v.a.clone();
    }
    "c30".to_string()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:45:15 flow_string");
    let m = std::collections::BTreeMap::from([("x", ItmString { a: source_string(), b: "c20".to_string() })]);
    let n = std::collections::BTreeMap::from([("y", ItmString { a: "c30".to_string(), b: "c20".to_string() })]);
    sink_string(map_val_string(&m, &n));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:52:15 ctrl_string");
    let m = std::collections::BTreeMap::from([("x", ItmString { a: "c20".to_string(), b: source_string() })]);
    let n = std::collections::BTreeMap::from([("y", ItmString { a: "c30".to_string(), b: "c20".to_string() })]);
    sink_string(map_val_string(&m, &n));
}
