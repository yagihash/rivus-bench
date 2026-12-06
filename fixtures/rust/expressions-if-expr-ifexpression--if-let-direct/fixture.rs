use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut o = None;
    if d() {
        o = Some(1);
    }
    if let Some(x) = o {
        t(2);
    } else {
        t(3);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_let_payload() {
    let _a = p("fixture.rs:22:8 flow_let_payload");
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(source())
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn flow_let_kept() {
    let _a = p("fixture.rs:37:8 flow_let_kept");
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = source();
    let _u: i64 = 40;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn flow_let_tag() {
    let _a = p("fixture.rs:52:8 flow_let_tag");
    let o: Option<i64> = if d() || source() < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:67:8 ctrl_1");
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = source();
    if let Some(v) = o {
        x = v;
    }
    sink(x);
}
