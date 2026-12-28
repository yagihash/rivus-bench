use crate::rt::{p, sink, sink_string, source, source_string};

// bystander--iter-alone: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let m = std::collections::HashMap::from([("a", source())]);
    let n = std::collections::HashMap::from([("a", 20)]);
    for e in m.iter() {
        sink(e.1.clone());
    }
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:14:15 ctrl_int");
    let m = std::collections::HashMap::from([("a", source())]);
    let n = std::collections::HashMap::from([("a", 20)]);
    for e in n.iter() {
        sink(e.1.clone());
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:23:15 flow_string");
    let m = std::collections::HashMap::from([("a", source_string())]);
    let n = std::collections::HashMap::from([("a", "c20".to_string())]);
    for e in m.iter() {
        sink_string(e.1.clone());
    }
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:32:15 ctrl_string");
    let m = std::collections::HashMap::from([("a", source_string())]);
    let n = std::collections::HashMap::from([("a", "c20".to_string())]);
    for e in n.iter() {
        sink_string(e.1.clone());
    }
}
