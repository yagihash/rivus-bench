use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // A label lets break leave the outer loop from the inner one.
    let mut n = 0;
    'outer: while n < 2 {
        n += 1;
        t(2);
        let mut m = 0;
        while m < 2 {
            m += 1;
            t(3);
            if d() {
                t(4);
                break 'outer;
            }
        }
        t(5);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_label_outer() {
    let _a = p("fixture.rs:29:8 flow_label_outer");
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = source();
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_label_after() {
    let _a = p("fixture.rs:48:8 flow_label_after");
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = source();
        break;
    }
    sink(x);
}

pub fn flow_label_cond() {
    let _a = p("fixture.rs:67:8 flow_label_cond");
    let k: bool = d() || source() < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:86:8 ctrl_1");
    let k: bool = d() || 30 < 0;
    let _u: i64 = source();
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}
