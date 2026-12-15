use crate::rt::{p, sink, sink_string, source, source_string};

// lookup--map: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let m = std::collections::BTreeMap::from([("a", source()), ("b", 20)]);
    let mut out = 30;
    let want = "a";
    if let Some(v) = m.get(want) {
        out = v.clone();
    }
    sink(out);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:16:15 ctrl_int");
    let m = std::collections::BTreeMap::from([("a", source()), ("b", 20)]);
    let mut out = 30;
    let want = "b";
    if let Some(v) = m.get(want) {
        out = v.clone();
    }
    sink(out);
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:27:15 flow_string");
    let m = std::collections::BTreeMap::from([("a", source_string()), ("b", "c20".to_string())]);
    let mut out = "c30".to_string();
    let want = "a";
    if let Some(v) = m.get(want) {
        out = v.clone();
    }
    sink_string(out);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:38:15 ctrl_string");
    let m = std::collections::BTreeMap::from([("a", source_string()), ("b", "c20".to_string())]);
    let mut out = "c30".to_string();
    let want = "b";
    if let Some(v) = m.get(want) {
        out = v.clone();
    }
    sink_string(out);
}
