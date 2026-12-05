use crate::rt::{d, p, t};

// A function of the fixture that a guard calls: it is a call made while the arm is being tried.
fn half(x: i32) -> i32 {
    let _a = p("fixture.rs:4:4 half");
    t(10);
    x / 2
}

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let mut o = None;
    if d() {
        o = Some(2);
    }
    if d() {
        o = Some(4);
    }
    if d() {
        o = Some(7);
    }
    // The guard is a chain of conditions (edition 2024): `let` tests the result of a call, `&&` goes on only if it matched. When the guard is
    // false the next arm is tried.
    match o {
        Some(x)
            if let 1..=2 = half(x)
                && x > 3 =>
        {
            t(2);
        }
        Some(_) => {
            t(3);
        }
        None => {
            t(4);
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_guard_first() {
    let _a = p("fixture.rs:46:8 flow_guard_first");
    let o: Option<i64> = if d() {
        Some(source())
    } else {
        None
    };
    let g: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) if let Some(w) = g => v + w,
        Some(v) => v,
        None => 30,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_guard_second() {
    let _a = p("fixture.rs:67:8 flow_guard_second");
    let o: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let g: Option<i64> = if d() {
        Some(source())
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) if let Some(w) = g => v + w,
        Some(v) => v,
        None => 30,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_guard_none() {
    let _a = p("fixture.rs:88:8 flow_guard_none");
    let o: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let g: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) if let Some(w) = g => v + w,
        Some(v) => v,
        None => source(),
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:109:8 ctrl_1");
    let o: Option<i64> = if d() {
        Some(10)
    } else {
        None
    };
    let g: Option<i64> = if d() {
        Some(20)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) if let Some(w) = g => v + w,
        Some(v) => v,
        None => 30,
    };
    let _u: i64 = source();
    sink(x);
}
