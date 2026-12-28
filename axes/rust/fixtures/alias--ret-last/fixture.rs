use crate::rt::{p, sink, sink_string, source, source_string};

// alias--ret-last: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    a: i64,
}

struct ItemsInt {
    xs: Vec<ObjInt>,
}

impl ItemsInt {
    fn first(&mut self) -> &mut ObjInt {
        let _a = p("fixture.rs:14:8 first");
        self.xs.first_mut().unwrap()
    }

    fn last(&mut self) -> &mut ObjInt {
        let _a = p("fixture.rs:19:8 last");
        self.xs.last_mut().unwrap()
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:25:15 flow_int");
    let mut t = ItemsInt { xs: vec![ObjInt { a: 20 }, ObjInt { a: 30 }] };
    t.last().a = source();
    sink(t.xs[1].a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:32:15 ctrl_int");
    let mut t = ItemsInt { xs: vec![ObjInt { a: 20 }, ObjInt { a: 30 }] };
    t.first().a = source();
    sink(t.xs[1].a.clone());
}

struct ObjString {
    a: String,
}

struct ItemsString {
    xs: Vec<ObjString>,
}

impl ItemsString {
    fn first(&mut self) -> &mut ObjString {
        let _a = p("fixture.rs:48:8 first");
        self.xs.first_mut().unwrap()
    }

    fn last(&mut self) -> &mut ObjString {
        let _a = p("fixture.rs:53:8 last");
        self.xs.last_mut().unwrap()
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:59:15 flow_string");
    let mut t = ItemsString { xs: vec![ObjString { a: "c20".to_string() }, ObjString { a: "c30".to_string() }] };
    t.last().a = source_string();
    sink_string(t.xs[1].a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:66:15 ctrl_string");
    let mut t = ItemsString { xs: vec![ObjString { a: "c20".to_string() }, ObjString { a: "c30".to_string() }] };
    t.first().a = source_string();
    sink_string(t.xs[1].a.clone());
}
