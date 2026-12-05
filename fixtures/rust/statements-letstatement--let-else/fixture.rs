use crate::rt::{d, p, t};

fn pick(ok: bool) -> Option<i32> {
    let _a = p("fixture.rs:3:4 pick");
    if ok { Some(5) } else { None }
}

pub fn fixture() {
    let _a = p("fixture.rs:8:8 fixture");
    t(1);
    // The pattern is refutable: when it does not match, the `else` block runs and has to diverge.
    let r = pick(d());
    let Some(x) = r else {
        t(2);
        return;
    };
    t(x);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_else_matched() {
    let _a = p("fixture.rs:25:8 flow_else_matched");
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(source())
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn flow_else_kept() {
    let _a = p("fixture.rs:41:8 flow_else_kept");
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = source();
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn flow_else_diverge() {
    let _a = p("fixture.rs:57:8 flow_else_diverge");
    let o: Option<i64> = if d() || source() < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:73:8 ctrl_1");
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(10)
    };
    let mut x: i64 = 20;
    let _u: i64 = source();
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}
