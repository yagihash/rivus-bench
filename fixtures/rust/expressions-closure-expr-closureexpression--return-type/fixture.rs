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

use crate::rt::{sink, source};

pub fn flow_arg() {
    let _a = p("fixture.rs:24:8 flow_arg");
    let u: i64 = 20;
    let f = |x: i64| -> i64 {
        let _a = p("fixture.rs:27:13 closure");
        x + 1
    };
    let a: i64 = source();
    let r = f(a);
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:36:8 ctrl_1");
    let u: i64 = source();
    let f = |x: i64| -> i64 {
        let _a = p("fixture.rs:39:13 closure");
        x + 1
    };
    let a: i64 = 10;
    let r = f(a);
    sink(r);
}
