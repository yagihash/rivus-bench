use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // A return type makes the body a block: `|x: i32| -> i32 { .. }`.
    let inc = |x: i32| -> i32 {
        let _a = p("fixture.rs:7:15 closure");
        t(2);
        if d() {
            t(3);
        }
        x + 1
    };
    let a = inc(1);
    t(100 + a);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_arg() {
    let _a = p("fixture.rs:24:8 flow_arg");
    let u: i64 = 20;
    let f = |x: i64| -> i64 {
        let _a = p("fixture.rs:27:13 closure");
        x
    };
    let a: i64 = source();
    let r = f(a);
    sink(r);
}

pub fn flow_arg_string() {
    let _a = p("fixture.rs:36:8 flow_arg_string");
    let u: String = "c20".to_string();
    let f = |x: String| -> String {
        let _a = p("fixture.rs:39:13 closure");
        x
    };
    let a: String = source_string();
    let r = f(a);
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:48:8 ctrl_1");
    let u: i64 = source();
    let f = |x: i64| -> i64 {
        let _a = p("fixture.rs:51:13 closure");
        x
    };
    let a: i64 = 10;
    let r = f(a);
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:60:8 ctrl_2");
    let u: String = source_string();
    let f = |x: String| -> String {
        let _a = p("fixture.rs:63:13 closure");
        x
    };
    let a: String = "c10".to_string();
    let r = f(a);
    sink_string(r);
}
