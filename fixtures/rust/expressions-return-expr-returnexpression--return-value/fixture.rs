use crate::rt::{d, p, t};

// Returns n + 1 from inside the loop, or 0 when the loop ends.
fn find(limit: u32) -> u32 {
    let _a = p("fixture.rs:4:4 find");
    t(10);
    let mut n = 0;
    while n < limit {
        t(11);
        if d() {
            t(12);
            return n + 1;
        }
        n += 1;
    }
    t(13);
    0
}

// The call of this function ends with `panic` when v is 2; the driver catches it.
fn check(v: u32) {
    let _a = p("fixture.rs:21:4 check");
    t(20);
    if v > 1 {
        t(21);
        panic!("too big");
    }
    t(22);
}

pub fn fixture() {
    let _a = p("fixture.rs:31:8 fixture");
    t(1);
    let v = find(2);
    check(v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_return_a() {
    let _a = p("fixture.rs:43:8 flow_return_a");
    fn run() -> i64 {
        let _a = p("fixture.rs:45:8 run");
        if d() {
            return source();
        }
        if 30 < 0 {
            return 0;
        }
        20
    }
    let _u: i64 = 40;
    let r = run();
    sink(r);
}

pub fn flow_return_tail() {
    let _a = p("fixture.rs:60:8 flow_return_tail");
    fn run() -> i64 {
        let _a = p("fixture.rs:62:8 run");
        if d() {
            return 10;
        }
        if 30 < 0 {
            return 0;
        }
        source()
    }
    let _u: i64 = 40;
    let r = run();
    sink(r);
}

pub fn flow_return_cond() {
    let _a = p("fixture.rs:77:8 flow_return_cond");
    fn run() -> i64 {
        let _a = p("fixture.rs:79:8 run");
        if d() {
            return 10;
        }
        if source() < 0 {
            return 0;
        }
        20
    }
    let _u: i64 = 40;
    let r = run();
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:94:8 ctrl_1");
    fn run() -> i64 {
        let _a = p("fixture.rs:96:8 run");
        if d() {
            return 10;
        }
        if 30 < 0 {
            return 0;
        }
        20
    }
    let _u: i64 = source();
    let r = run();
    sink(r);
}
