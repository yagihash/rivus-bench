use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // FnMut: the closure changes what it captures (a unique borrow), so it has to be `mut` to be called.
    let mut total = 0;
    let mut bump = |by: i32| {
        let _a = p("fixture.rs:8:20 closure");
        t(2);
        total += by;
        if d() {
            t(3);
        }
    };
    bump(1);
    bump(2);
    t(100 + total);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_arg_into_capture() {
    let _a = p("fixture.rs:26:8 flow_arg_into_capture");
    let mut total: i64 = 20;
    let u: i64 = 30;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:30:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = source();
    bump(a);
    sink(total);
}

pub fn flow_capture() {
    let _a = p("fixture.rs:41:8 flow_capture");
    let mut total: i64 = source();
    let u: i64 = 30;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:45:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = 10;
    bump(a);
    sink(total);
}

pub fn flow_arg_into_capture_string() {
    let _a = p("fixture.rs:56:8 flow_arg_into_capture_string");
    let mut total: String = "c20".to_string();
    let u: String = "c30".to_string();
    let mut bump = |by: String| {
        let _a = p("fixture.rs:60:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: String = source_string();
    bump(a);
    sink_string(total);
}

pub fn flow_capture_string() {
    let _a = p("fixture.rs:71:8 flow_capture_string");
    let mut total: String = source_string();
    let u: String = "c30".to_string();
    let mut bump = |by: String| {
        let _a = p("fixture.rs:75:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: String = "c10".to_string();
    bump(a);
    sink_string(total);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:86:8 ctrl_1");
    let mut total: i64 = 20;
    let u: i64 = source();
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:90:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = 10;
    bump(a);
    sink(total);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:101:8 ctrl_2");
    let mut total: String = "c20".to_string();
    let u: String = source_string();
    let mut bump = |by: String| {
        let _a = p("fixture.rs:105:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: String = "c10".to_string();
    bump(a);
    sink_string(total);
}
