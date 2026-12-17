use crate::rt::{p, sink, sink_string, source, source_string};

// dyn--store-impls: for each type a flow function and its control, which differs from it in one line.

trait HandlerInt {
    fn handle(&self, v: i64);
}

struct LogHInt;

impl HandlerInt for LogHInt {
    fn handle(&self, v: i64) {
        let _a = p("fixture.rs:12:8 handle");
        sink(v);
    }
}

struct DropHInt;

impl HandlerInt for DropHInt {
    fn handle(&self, _v: i64) {
        let _a = p("fixture.rs:21:8 handle");
        sink(20);
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:27:15 flow_int");
    let mut m: std::collections::HashMap<std::any::TypeId, Box<dyn std::any::Any>> = std::collections::HashMap::new();
    m.insert(std::any::TypeId::of::<dyn HandlerInt>(), Box::new(Box::new(LogHInt) as Box<dyn HandlerInt>));
    let s = source();
    m[&std::any::TypeId::of::<dyn HandlerInt>()].downcast_ref::<Box<dyn HandlerInt>>().unwrap().handle(s);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:35:15 ctrl_int");
    let mut m: std::collections::HashMap<std::any::TypeId, Box<dyn std::any::Any>> = std::collections::HashMap::new();
    m.insert(std::any::TypeId::of::<dyn HandlerInt>(), Box::new(Box::new(DropHInt) as Box<dyn HandlerInt>));
    let s = source();
    m[&std::any::TypeId::of::<dyn HandlerInt>()].downcast_ref::<Box<dyn HandlerInt>>().unwrap().handle(s);
}

trait HandlerString {
    fn handle(&self, v: String);
}

struct LogHString;

impl HandlerString for LogHString {
    fn handle(&self, v: String) {
        let _a = p("fixture.rs:50:8 handle");
        sink_string(v);
    }
}

struct DropHString;

impl HandlerString for DropHString {
    fn handle(&self, _v: String) {
        let _a = p("fixture.rs:59:8 handle");
        sink_string("c20".to_string());
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:65:15 flow_string");
    let mut m: std::collections::HashMap<std::any::TypeId, Box<dyn std::any::Any>> = std::collections::HashMap::new();
    m.insert(std::any::TypeId::of::<dyn HandlerString>(), Box::new(Box::new(LogHString) as Box<dyn HandlerString>));
    let s = source_string();
    m[&std::any::TypeId::of::<dyn HandlerString>()].downcast_ref::<Box<dyn HandlerString>>().unwrap().handle(s);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:73:15 ctrl_string");
    let mut m: std::collections::HashMap<std::any::TypeId, Box<dyn std::any::Any>> = std::collections::HashMap::new();
    m.insert(std::any::TypeId::of::<dyn HandlerString>(), Box::new(Box::new(DropHString) as Box<dyn HandlerString>));
    let s = source_string();
    m[&std::any::TypeId::of::<dyn HandlerString>()].downcast_ref::<Box<dyn HandlerString>>().unwrap().handle(s);
}
