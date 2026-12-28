use crate::rt::{p, sink, sink_string, source, source_string};

// alias--ret-ensure: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    a: i64,
}

struct TableInt {
    m: std::collections::BTreeMap<&'static str, ObjInt>,
}

impl TableInt {
    fn ensure(&mut self, k: &'static str) -> &mut ObjInt {
        let _a = p("fixture.rs:14:8 ensure");
        if !self.m.contains_key(k) {
            self.m.insert(k, ObjInt { a: 20 });
        }
        self.m.get_mut(k).unwrap()
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:23:15 flow_int");
    let mut t = TableInt { m: std::collections::BTreeMap::from([("b", ObjInt { a: 30 })]) };
    t.ensure("a").a = source();
    t.ensure("a");
    sink(t.m["a"].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:31:15 ctrl_int");
    let mut t = TableInt { m: std::collections::BTreeMap::from([("b", ObjInt { a: 30 })]) };
    t.ensure("b").a = source();
    t.ensure("a");
    sink(t.m["a"].a.clone());
}

struct ObjString {
    a: String,
}

struct TableString {
    m: std::collections::BTreeMap<&'static str, ObjString>,
}

impl TableString {
    fn ensure(&mut self, k: &'static str) -> &mut ObjString {
        let _a = p("fixture.rs:48:8 ensure");
        if !self.m.contains_key(k) {
            self.m.insert(k, ObjString { a: "c20".to_string() });
        }
        self.m.get_mut(k).unwrap()
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:57:15 flow_string");
    let mut t = TableString { m: std::collections::BTreeMap::from([("b", ObjString { a: "c30".to_string() })]) };
    t.ensure("a").a = source_string();
    t.ensure("a");
    sink_string(t.m["a"].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:65:15 ctrl_string");
    let mut t = TableString { m: std::collections::BTreeMap::from([("b", ObjString { a: "c30".to_string() })]) };
    t.ensure("b").a = source_string();
    t.ensure("a");
    sink_string(t.m["a"].a.clone());
}
