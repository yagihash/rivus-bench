use crate::rt::{d, p, t};

// A function of the fixture that the last condition calls: it is a call made while the condition is being tested.
fn f(x: i32) -> Result<i32, i32> {
    let _a = p("fixture.rs:4:4 f");
    if d() {
        return Ok(x);
    }
    Err(x)
}

pub fn fixture() {
    let _a = p("fixture.rs:12:8 fixture");
    t(1);
    // Each condition of the chain ends the loop once: `cur` is None, `d()` is false, or `f` gives Err. The body advances `cur` and ends
    // the sequence at 2, so the loop is bounded. (The conditions are on one line: the checks want the `{` on the loop line.)
    let mut cur = Some(1);
    while let Some(x) = cur && d() && let Ok(y) = f(x) {
        t(2);
        if y < 2 {
            cur = Some(y + 1);
        } else {
            cur = None;
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_chain_first() {
    let _a = p("fixture.rs:33:8 flow_chain_first");
    let mut o1: Option<i64> = if d() {
        Some(source())
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn flow_chain_second() {
    let _a = p("fixture.rs:54:8 flow_chain_second");
    let mut o1: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(source())
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn flow_chain_kept() {
    let _a = p("fixture.rs:75:8 flow_chain_kept");
    let mut o1: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = source();
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:96:8 ctrl_1");
    let mut o1: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = source();
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    sink(x);
}
