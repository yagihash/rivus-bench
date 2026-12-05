use crate::rt::{d, p, t};

fn lo() -> i32 {
    let _a = p("fixture.rs:3:4 lo");
    t(5);
    1
}

fn hi() -> i32 {
    let _a = p("fixture.rs:9:4 hi");
    t(6);
    3
}

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let mut n = 0;
    if d() {
        n = 1;
    }
    // a..=b: the end is in the range.
    let r = (lo() + n)
        ..=hi();
    let s = *r.start();
    let e = *r.end();
    t(100 + s * 10 + e);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_start() {
    let _a = p("fixture.rs:35:8 flow_start");
    let _k = 30;
    let a: i64 = source();
    let b: i64 = 20;
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    sink(*s ^ *e);
}

pub fn flow_end() {
    let _a = p("fixture.rs:46:8 flow_end");
    let _k = 30;
    let a: i64 = 10;
    let b: i64 = source();
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    sink(*s ^ *e);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:57:8 ctrl_1");
    let _k = source();
    let a: i64 = 10;
    let b: i64 = 20;
    let r = a..=b;
    let s = r.start();
    let e = r.end();
    sink(*s ^ *e);
}
