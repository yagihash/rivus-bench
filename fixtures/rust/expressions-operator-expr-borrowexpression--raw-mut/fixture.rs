use crate::rt::{p, t};

// A borrow takes the address of a place and calls nothing, so the fixture only has the borrow, bound to a variable.
pub fn fixture() {
    let _a = p("fixture.rs:4:8 fixture");
    t(1);
    let mut x = 1;
    let _r = &raw mut x;
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_read() {
    let _a = p("fixture.rs:16:8 flow_read");
    let mut x: i64 = source();
    let _k = 30;
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = 20; }
    sink(if crate::rt::d() { seen } else { x });
}

pub fn flow_write() {
    let _a = p("fixture.rs:26:8 flow_write");
    let mut x: i64 = 10;
    let _k = 30;
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = source(); }
    sink(if crate::rt::d() { seen } else { x });
}

pub fn flow_read_string() {
    let _a = p("fixture.rs:36:8 flow_read_string");
    let mut x: String = source_string();
    let _k = "c30".to_string();
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = "c20".to_string(); }
    sink_string(if crate::rt::d() { seen } else { x });
}

pub fn flow_write_string() {
    let _a = p("fixture.rs:46:8 flow_write_string");
    let mut x: String = "c10".to_string();
    let _k = "c30".to_string();
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = source_string(); }
    sink_string(if crate::rt::d() { seen } else { x });
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:56:8 ctrl_1");
    let mut x: i64 = 10;
    let _k = source();
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = 20; }
    sink(if crate::rt::d() { seen } else { x });
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:66:8 ctrl_2");
    let mut x: String = "c10".to_string();
    let _k = source_string();
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = "c20".to_string(); }
    sink_string(if crate::rt::d() { seen } else { x });
}
