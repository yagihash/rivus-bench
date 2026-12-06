use crate::rt::{p, t};

fn one() -> i32 {
    let _a = p("fixture.rs:3:4 one");
    t(5);
    1
}

fn two() -> i32 {
    let _a = p("fixture.rs:9:4 two");
    t(6);
    2
}

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    // The operands are evaluated in the order they are written.
    let tp = (
        two(),
        one(),
        3,
    );
    t(100 + tp.0 * 100 + tp.1 * 10 + tp.2);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_first() {
    let _a = p("fixture.rs:32:8 flow_first");
    let _k = 30;
    let a: i64 = source();
    let b: i64 = 20;
    let t = (a, b);
    sink(if crate::rt::d() { t.0 } else { t.1 });
}

pub fn flow_second() {
    let _a = p("fixture.rs:41:8 flow_second");
    let _k = 30;
    let a: i64 = 10;
    let b: i64 = source();
    let t = (a, b);
    sink(if crate::rt::d() { t.0 } else { t.1 });
}

pub fn flow_first_string() {
    let _a = p("fixture.rs:50:8 flow_first_string");
    let _k = "c30".to_string();
    let a: String = source_string();
    let b: String = "c20".to_string();
    let t = (a, b);
    sink_string(if crate::rt::d() { t.0 } else { t.1 });
}

pub fn flow_second_string() {
    let _a = p("fixture.rs:59:8 flow_second_string");
    let _k = "c30".to_string();
    let a: String = "c10".to_string();
    let b: String = source_string();
    let t = (a, b);
    sink_string(if crate::rt::d() { t.0 } else { t.1 });
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:68:8 ctrl_1");
    let _k = source();
    let a: i64 = 10;
    let b: i64 = 20;
    let t = (a, b);
    sink(if crate::rt::d() { t.0 } else { t.1 });
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:77:8 ctrl_2");
    let _k = source_string();
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let t = (a, b);
    sink_string(if crate::rt::d() { t.0 } else { t.1 });
}
