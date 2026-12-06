use crate::rt::{d, p, t};

// `'b: 'a` lets the function return either reference as a `&'a i32`.
fn longer<'a, 'b>(x: &'a i32, y: &'b i32) -> &'a i32 where 'b: 'a {
    let _a = p("fixture.rs:4:4 longer");
    t(7);
    if d() {
        x
    } else {
        y
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:14:8 fixture");
    t(1);
    let a = 1;
    let b = 2;
    let r = longer(&a, &b);
    t(100 + *r);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
where 'b: 'a {
    let _a = p("fixture.rs:28:4 fl_pick");
    if c { x } else { y }
}

pub fn flow_first() {
    let _a = p("fixture.rs:34:8 flow_first");
    let a: i64 = source();
    let b: i64 = 20;
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn flow_second() {
    let _a = p("fixture.rs:45:8 flow_second");
    let a: i64 = 10;
    let b: i64 = source();
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn flow_first_string() {
    let _a = p("fixture.rs:56:8 flow_first_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink_string(v);
}

pub fn flow_second_string() {
    let _a = p("fixture.rs:67:8 flow_second_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let u: String = "c30".to_string();
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink_string(v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:78:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = source();
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink(v);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:89:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = source_string();
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    sink_string(v);
}
