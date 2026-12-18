use crate::rt::{p, sink, sink_string, source, source_string};

// dyn--store-direct: for each type a flow function and its control, which differs from it in one line.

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

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:18:15 flow_int");
    let mut m: std::collections::HashMap<std::any::TypeId, Box<dyn std::any::Any>> = std::collections::HashMap::new();
    m.insert(std::any::TypeId::of::<dyn HandlerInt>(), Box::new(Box::new(LogHInt) as Box<dyn HandlerInt>));
    let s = source();
    m[&std::any::TypeId::of::<dyn HandlerInt>()].downcast_ref::<Box<dyn HandlerInt>>().unwrap().handle(s);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:26:15 ctrl_int");
    let mut m: std::collections::HashMap<std::any::TypeId, Box<dyn std::any::Any>> = std::collections::HashMap::new();
    m.insert(std::any::TypeId::of::<dyn HandlerInt>(), Box::new(Box::new(LogHInt) as Box<dyn HandlerInt>));
    let s = source();
    m[&std::any::TypeId::of::<dyn HandlerInt>()].downcast_ref::<Box<dyn HandlerInt>>().unwrap().handle(20);
}

trait HandlerString {
    fn handle(&self, v: String);
}

struct LogHString;

impl HandlerString for LogHString {
    fn handle(&self, v: String) {
        let _a = p("fixture.rs:41:8 handle");
        sink_string(v);
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:47:15 flow_string");
    let mut m: std::collections::HashMap<std::any::TypeId, Box<dyn std::any::Any>> = std::collections::HashMap::new();
    m.insert(std::any::TypeId::of::<dyn HandlerString>(), Box::new(Box::new(LogHString) as Box<dyn HandlerString>));
    let s = source_string();
    m[&std::any::TypeId::of::<dyn HandlerString>()].downcast_ref::<Box<dyn HandlerString>>().unwrap().handle(s);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:55:15 ctrl_string");
    let mut m: std::collections::HashMap<std::any::TypeId, Box<dyn std::any::Any>> = std::collections::HashMap::new();
    m.insert(std::any::TypeId::of::<dyn HandlerString>(), Box::new(Box::new(LogHString) as Box<dyn HandlerString>));
    let s = source_string();
    m[&std::any::TypeId::of::<dyn HandlerString>()].downcast_ref::<Box<dyn HandlerString>>().unwrap().handle("c20".to_string());
}
