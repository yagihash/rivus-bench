use crate::rt::{d, p, t};

// Leaves the loop and the function at once: the call ends with `return` before the closing brace.
fn early() {
    let _a = p("fixture.rs:4:4 early");
    t(10);
    let mut n = 0;
    loop {
        t(11);
        if n >= 1 || d() {
            t(12);
            return;
        }
        n += 1;
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:18:8 fixture");
    t(1);
    early();
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_return_early() {
    let _a = p("fixture.rs:29:8 flow_return_early");
    fn run(o: &mut i64) {
        let _a = p("fixture.rs:31:8 run");
        *o = source();
        if d() {
            return;
        }
        if 30 < 0 {
            return;
        }
        *o = 20;
    }
    let mut x: i64 = 40;
    run(&mut x);
    sink(x);
}

pub fn flow_return_late() {
    let _a = p("fixture.rs:47:8 flow_return_late");
    fn run(o: &mut i64) {
        let _a = p("fixture.rs:49:8 run");
        *o = 10;
        if d() {
            return;
        }
        if 30 < 0 {
            return;
        }
        *o = source();
    }
    let mut x: i64 = 40;
    run(&mut x);
    sink(x);
}

pub fn flow_return_skip() {
    let _a = p("fixture.rs:65:8 flow_return_skip");
    fn run(o: &mut i64) {
        let _a = p("fixture.rs:67:8 run");
        *o = 10;
        if d() {
            return;
        }
        if source() < 0 {
            return;
        }
        *o = 20;
    }
    let mut x: i64 = 40;
    run(&mut x);
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:83:8 ctrl_1");
    fn run(o: &mut i64) {
        let _a = p("fixture.rs:85:8 run");
        *o = 10;
        if d() {
            return;
        }
        if 30 < 0 {
            return;
        }
        *o = 20;
    }
    let mut x: i64 = source();
    run(&mut x);
    sink(x);
}
