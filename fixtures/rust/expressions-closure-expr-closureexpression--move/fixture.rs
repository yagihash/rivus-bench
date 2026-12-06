use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // move: the closure owns a copy of the captured value, so changing it leaves the original alone.
    let mut n = 1;
    let mut count = move || {
        let _a = p("fixture.rs:8:26 closure");
        t(2);
        n += 1;
        if d() {
            t(3);
        }
        n
    };
    let a = count();
    let b = count();
    t(100 + a + b);
    t(200 + n);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_copy_at_creation() {
    let _a = p("fixture.rs:28:8 flow_copy_at_creation");
    let mut x: i64 = source();
    let f = move || {
        let _a = p("fixture.rs:31:18 closure");
        x
    };
    x = 20;
    let w = x;
    let r = f();
    sink(r);
}

pub fn flow_copy_at_creation_string() {
    let _a = p("fixture.rs:41:8 flow_copy_at_creation_string");
    let mut x: String = source_string();
    let f = move || {
        let _a = p("fixture.rs:44:18 closure");
        x
    };
    x = "c20".to_string();
    let w = x;
    let r = f();
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:54:8 ctrl_1");
    let mut x: i64 = 10;
    let f = move || {
        let _a = p("fixture.rs:57:18 closure");
        x
    };
    x = source();
    let w = x;
    let r = f();
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:67:8 ctrl_2");
    let mut x: String = "c10".to_string();
    let f = move || {
        let _a = p("fixture.rs:70:18 closure");
        x
    };
    x = source_string();
    let w = x;
    let r = f();
    sink_string(r);
}
