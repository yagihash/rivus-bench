use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut x = 6;
    if d() {
        x = 7;
    }
    // Reading through a raw pointer is allowed only in an unsafe block. It calls nothing.
    let ptr = &raw const x;
    let v = unsafe { *ptr };
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_unsafe_deref() {
    let _a = p("fixture.rs:21:8 flow_unsafe_deref");
    let x: i64 = source();
    let w: i64 = 20;
    let ptr = &raw const x;
    let v = unsafe { (*ptr).clone() };
    sink(v);
}

pub fn flow_unsafe_deref_string() {
    let _a = p("fixture.rs:30:8 flow_unsafe_deref_string");
    let x: String = source_string();
    let w: String = "c20".to_string();
    let ptr = &raw const x;
    let v = unsafe { (*ptr).clone() };
    sink_string(v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:39:8 ctrl_1");
    let x: i64 = 10;
    let w: i64 = source();
    let ptr = &raw const x;
    let v = unsafe { (*ptr).clone() };
    sink(v);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:48:8 ctrl_2");
    let x: String = "c10".to_string();
    let w: String = source_string();
    let ptr = &raw const x;
    let v = unsafe { (*ptr).clone() };
    sink_string(v);
}
