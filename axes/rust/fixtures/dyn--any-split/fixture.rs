use crate::rt::{p, sink, sink_string, source, source_string};

// dyn--any-split: for each type a flow function and its control, which differs from it in one line.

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

fn put_int() -> Box<dyn std::any::Any> {
    let _a = p("fixture.rs:18:4 put_int");
    Box::new(Box::new(LogHInt) as Box<dyn HandlerInt>)
}

fn run_int(b: &Box<dyn std::any::Any>, v: i64) {
    let _a = p("fixture.rs:23:4 run_int");
    b.downcast_ref::<Box<dyn HandlerInt>>().unwrap().handle(v);
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:28:15 flow_int");
    let b = put_int();
    let s = source();
    run_int(&b, s);
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:35:15 ctrl_int");
    let b = put_int();
    let s = source();
    run_int(&b, 20);
}

trait HandlerString {
    fn handle(&self, v: String);
}

struct LogHString;

impl HandlerString for LogHString {
    fn handle(&self, v: String) {
        let _a = p("fixture.rs:49:8 handle");
        sink_string(v);
    }
}

fn put_string() -> Box<dyn std::any::Any> {
    let _a = p("fixture.rs:55:4 put_string");
    Box::new(Box::new(LogHString) as Box<dyn HandlerString>)
}

fn run_string(b: &Box<dyn std::any::Any>, v: String) {
    let _a = p("fixture.rs:60:4 run_string");
    b.downcast_ref::<Box<dyn HandlerString>>().unwrap().handle(v);
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:65:15 flow_string");
    let b = put_string();
    let s = source_string();
    run_string(&b, s);
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:72:15 ctrl_string");
    let b = put_string();
    let s = source_string();
    run_string(&b, "c20".to_string());
}
