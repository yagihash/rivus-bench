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

use crate::rt::{sink, source};

fn fl_pick<'a, 'b>(c: bool, x: &'a i64, y: &'b i64) -> &'a i64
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
    let v = *r;
    sink(v);
}

pub fn flow_second() {
    let _a = p("fixture.rs:45:8 flow_second");
    let a: i64 = 10;
    let b: i64 = source();
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = *r;
    sink(v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:56:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = source();
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = *r;
    sink(v);
}
