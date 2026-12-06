use crate::rt::{d, p, t};

// `*` on a reference or a Box of std is built in and calls nothing of the fixture.
pub fn fixture() {
    let _a = p("fixture.rs:4:8 fixture");
    t(1);
    let mut x = 6;
    if d() {
        x = 7;
    }
    let r = &x;
    let b = Box::new(x);
    t(100 + *r);
    t(200 + *b);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_read() {
    let _a = p("fixture.rs:22:8 flow_read");
    let x: i64 = source();
    let _k = 20;
    let r = &x;
    let v = (*r).clone();
    sink(v);
}

pub fn flow_read_string() {
    let _a = p("fixture.rs:31:8 flow_read_string");
    let x: String = source_string();
    let _k = "c20".to_string();
    let r = &x;
    let v = (*r).clone();
    sink_string(v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:40:8 ctrl_1");
    let x: i64 = 10;
    let _k = source();
    let r = &x;
    let v = (*r).clone();
    sink(v);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:49:8 ctrl_2");
    let x: String = "c10".to_string();
    let _k = source_string();
    let r = &x;
    let v = (*r).clone();
    sink_string(v);
}
