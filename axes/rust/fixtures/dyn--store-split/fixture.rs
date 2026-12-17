use crate::rt::{p, sink, sink_string, source, source_string};

// dyn--store-split: for each type a flow function and its control, which differs from it in one line.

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

fn put_int(m: &mut std::collections::HashMap<std::any::TypeId, Box<dyn std::any::Any>>) {
    let _a = p("fixture.rs:18:4 put_int");
    m.insert(std::any::TypeId::of::<dyn HandlerInt>(), Box::new(Box::new(LogHInt) as Box<dyn HandlerInt>));
}

fn run_int(m: &std::collections::HashMap<std::any::TypeId, Box<dyn std::any::Any>>, v: i64) {
    let _a = p("fixture.rs:23:4 run_int");
    m[&std::any::TypeId::of::<dyn HandlerInt>()].downcast_ref::<Box<dyn HandlerInt>>().unwrap().handle(v);
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:28:15 flow_int");
    let mut m: std::collections::HashMap<std::any::TypeId, Box<dyn std::any::Any>> = std::collections::HashMap::new();
    put_int(&mut m);
    let s = source();
    run_int(&m, s);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:36:15 ctrl_int");
    let mut m: std::collections::HashMap<std::any::TypeId, Box<dyn std::any::Any>> = std::collections::HashMap::new();
    put_int(&mut m);
    let s = source();
    run_int(&m, 20);
}

trait HandlerString {
    fn handle(&self, v: String);
}

struct LogHString;

impl HandlerString for LogHString {
    fn handle(&self, v: String) {
        let _a = p("fixture.rs:51:8 handle");
        sink_string(v);
    }
}

fn put_string(m: &mut std::collections::HashMap<std::any::TypeId, Box<dyn std::any::Any>>) {
    let _a = p("fixture.rs:57:4 put_string");
    m.insert(std::any::TypeId::of::<dyn HandlerString>(), Box::new(Box::new(LogHString) as Box<dyn HandlerString>));
}

fn run_string(m: &std::collections::HashMap<std::any::TypeId, Box<dyn std::any::Any>>, v: String) {
    let _a = p("fixture.rs:62:4 run_string");
    m[&std::any::TypeId::of::<dyn HandlerString>()].downcast_ref::<Box<dyn HandlerString>>().unwrap().handle(v);
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:67:15 flow_string");
    let mut m: std::collections::HashMap<std::any::TypeId, Box<dyn std::any::Any>> = std::collections::HashMap::new();
    put_string(&mut m);
    let s = source_string();
    run_string(&m, s);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:75:15 ctrl_string");
    let mut m: std::collections::HashMap<std::any::TypeId, Box<dyn std::any::Any>> = std::collections::HashMap::new();
    put_string(&mut m);
    let s = source_string();
    run_string(&m, "c20".to_string());
}
