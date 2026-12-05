use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // FnOnce: the closure moves what it captures out of itself, so it can be called once.
    let s = String::from("ab");
    let eat = || {
        let _a = p("fixture.rs:8:15 closure");
        t(2);
        let owned = s;
        if d() {
            t(3);
        }
        owned.len()
    };
    let n = eat();
    t(100 + n as i32);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_moved_capture() {
    let _a = p("fixture.rs:26:8 flow_moved_capture");
    let a: i64 = source();
    let u: i64 = 20;
    let s = Box::new(a);
    let eat = || {
        let _a = p("fixture.rs:31:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:40:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    let s = Box::new(a);
    let eat = || {
        let _a = p("fixture.rs:45:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink(r);
}
