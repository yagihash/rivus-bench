use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // Fn: the closure only reads what it captures (a shared borrow), so it can be called again and again.
    let base = 10;
    let add = |x: i32, (lo, hi): (i32, i32)| {
        let _a = p("fixture.rs:8:15 closure");
        t(2);
        if d() {
            t(3);
        }
        x + base + lo + hi
    };
    let a = add(1, (2, 3));
    t(100 + a);
    let b = add(4, (5, 6));
    t(100 + b);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_arg() {
    let _a = p("fixture.rs:27:8 flow_arg");
    let base: i64 = 20;
    let u: i64 = 30;
    let f = |x: i64| {
        let _a = p("fixture.rs:31:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = source();
    let r = f(a);
    sink(r);
}

pub fn flow_capture() {
    let _a = p("fixture.rs:41:8 flow_capture");
    let base: i64 = source();
    let u: i64 = 30;
    let f = |x: i64| {
        let _a = p("fixture.rs:45:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = 10;
    let r = f(a);
    sink(r);
}

pub fn flow_arg_string() {
    let _a = p("fixture.rs:55:8 flow_arg_string");
    let base: String = "c20".to_string();
    let u: String = "c30".to_string();
    let f = |x: String| {
        let _a = p("fixture.rs:59:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = source_string();
    let r = f(a);
    sink_string(r);
}

pub fn flow_capture_string() {
    let _a = p("fixture.rs:69:8 flow_capture_string");
    let base: String = source_string();
    let u: String = "c30".to_string();
    let f = |x: String| {
        let _a = p("fixture.rs:73:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = "c10".to_string();
    let r = f(a);
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:83:8 ctrl_1");
    let base: i64 = 20;
    let u: i64 = source();
    let f = |x: i64| {
        let _a = p("fixture.rs:87:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: i64 = 10;
    let r = f(a);
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:97:8 ctrl_2");
    let base: String = "c20".to_string();
    let u: String = source_string();
    let f = |x: String| {
        let _a = p("fixture.rs:101:13 closure");
        let c = base.clone();
        if crate::rt::d() { x } else { c }
    };
    let a: String = "c10".to_string();
    let r = f(a);
    sink_string(r);
}
