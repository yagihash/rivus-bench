use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // An unlabeled break leaves the innermost loop only.
    let mut n = 0;
    while n < 2 {
        n += 1;
        t(2);
        let mut m = 0;
        while m < 2 {
            m += 1;
            t(3);
            if d() {
                t(4);
                break;
            }
        }
        t(5);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_break_early() {
    let _a = p("fixture.rs:29:8 flow_break_early");
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = source();
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_break_late() {
    let _a = p("fixture.rs:45:8 flow_break_late");
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = source();
        break;
    }
    sink(x);
}

pub fn flow_break_cond() {
    let _a = p("fixture.rs:61:8 flow_break_cond");
    let k: bool = d() || source() < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:77:8 ctrl_1");
    let k: bool = d() || 30 < 0;
    let _u: i64 = source();
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}
