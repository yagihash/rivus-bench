use crate::rt::{d, p, t};

// The parentheses make the sum happen before the product: the result is (a + 1) * 2, not a + 2.
fn one() -> i32 {
    let _a = p("fixture.rs:4:4 one");
    t(5);
    1
}

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let mut a = 3;
    if d() {
        a = 4;
    }
    let r = (a +
        one()) * 2;
    t(100 + r);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_left() {
    let _a = p("fixture.rs:27:8 flow_left");
    let a: i64 = source();
    let b: i64 = 20;
    let _k = 30;
    #[allow(unused_parens)]
    let r = (if crate::rt::d() { a } else { b });
    sink(r);
}

pub fn flow_right() {
    let _a = p("fixture.rs:37:8 flow_right");
    let a: i64 = 10;
    let b: i64 = source();
    let _k = 30;
    #[allow(unused_parens)]
    let r = (if crate::rt::d() { a } else { b });
    sink(r);
}

pub fn flow_left_string() {
    let _a = p("fixture.rs:47:8 flow_left_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let _k = "c30".to_string();
    #[allow(unused_parens)]
    let r = (if crate::rt::d() { a } else { b });
    sink_string(r);
}

pub fn flow_right_string() {
    let _a = p("fixture.rs:57:8 flow_right_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let _k = "c30".to_string();
    #[allow(unused_parens)]
    let r = (if crate::rt::d() { a } else { b });
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:67:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = source();
    #[allow(unused_parens)]
    let r = (if crate::rt::d() { a } else { b });
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:77:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let _k = source_string();
    #[allow(unused_parens)]
    let r = (if crate::rt::d() { a } else { b });
    sink_string(r);
}
