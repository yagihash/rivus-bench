use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut r: Result<i32, i32> = Ok(1);
    if d() {
        r = Err(2);
    }
    // An or-pattern in `let` has to be irrefutable as a whole: together the alternatives cover every value of the type.
    let (
        Ok(x)
        | Err(x)
    ) = r;
    if x > 1 {
        t(2);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_or_ok() {
    let _a = p("fixture.rs:25:8 flow_or_ok");
    let r: Result<i64, i64> = if d() {
        Ok(source())
    } else {
        Err(20)
    };
    let _u: i64 = 30;
    let (
        Ok(x)
        | Err(x)
    ) = r;
    sink(x);
}

pub fn flow_or_err() {
    let _a = p("fixture.rs:40:8 flow_or_err");
    let r: Result<i64, i64> = if d() {
        Ok(10)
    } else {
        Err(source())
    };
    let _u: i64 = 30;
    let (
        Ok(x)
        | Err(x)
    ) = r;
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:55:8 ctrl_1");
    let r: Result<i64, i64> = if d() {
        Ok(10)
    } else {
        Err(20)
    };
    let _u: i64 = source();
    let (
        Ok(x)
        | Err(x)
    ) = r;
    sink(x);
}
