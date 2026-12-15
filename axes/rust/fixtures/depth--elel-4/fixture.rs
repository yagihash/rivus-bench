use crate::rt::{p, sink, sink_string, source, source_string};

// depth--elel-4: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let mut inner = std::collections::HashMap::new();
    inner.insert("a", vec![20, 30]);
    let mut m = std::collections::HashMap::new();
    m.insert("k", vec![inner]);
    m.get_mut("k").unwrap()[0].get_mut("a").unwrap()[0] = source();
    sink(m["k"][0]["a"][0].clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:15:15 ctrl_int");
    let mut inner = std::collections::HashMap::new();
    inner.insert("a", vec![20, 30]);
    let mut m = std::collections::HashMap::new();
    m.insert("k", vec![inner]);
    m.get_mut("k").unwrap()[0].get_mut("a").unwrap()[0] = source();
    sink(m["k"][0]["a"][1].clone());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:25:15 flow_string");
    let mut inner = std::collections::HashMap::new();
    inner.insert("a", vec!["c20".to_string(), "c30".to_string()]);
    let mut m = std::collections::HashMap::new();
    m.insert("k", vec![inner]);
    m.get_mut("k").unwrap()[0].get_mut("a").unwrap()[0] = source_string();
    sink_string(m["k"][0]["a"][0].clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:35:15 ctrl_string");
    let mut inner = std::collections::HashMap::new();
    inner.insert("a", vec!["c20".to_string(), "c30".to_string()]);
    let mut m = std::collections::HashMap::new();
    m.insert("k", vec![inner]);
    m.get_mut("k").unwrap()[0].get_mut("a").unwrap()[0] = source_string();
    sink_string(m["k"][0]["a"][1].clone());
}
