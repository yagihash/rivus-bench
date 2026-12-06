use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // The loop ends when the pattern no longer matches: pop gives None.
    let mut v = vec![1, 2];
    while let Some(x) = v.pop() {
        t(2);
        if d() {
            t(3);
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_let_payload() {
    let _a = p("fixture.rs:21:8 flow_let_payload");
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(source())
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_let_skip() {
    let _a = p("fixture.rs:37:8 flow_let_skip");
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = source();
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_let_tag() {
    let _a = p("fixture.rs:53:8 flow_let_tag");
    let mut o: Option<i64> = if d() || source() < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:69:8 ctrl_1");
    let mut o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = source();
    while let Some(v) = o {
        x = v;
        o = None;
    }
    sink(x);
}
