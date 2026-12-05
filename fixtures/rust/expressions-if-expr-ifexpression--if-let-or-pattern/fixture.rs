use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    let mut o = Some(1);
    if d() {
        o = Some(2);
    }
    if d() {
        o = Some(3);
    }
    // The pattern has alternatives: the branch is taken when either one matches (`Some(1)` or `Some(2)`), and the `else` branch when none does (`Some(3)`).
    if let Some(1) | Some(2) = o {
        t(2);
    } else {
        t(3);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_or_ok() {
    let _a = p("fixture.rs:26:8 flow_or_ok");
    let r: Result<i64, i64> = if d() {
        Ok(source())
    } else {
        Err(20)
    };
    let o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let _u: i64 = 30;
    let x: i64 = if let Some(Ok(v) | Err(v)) = o {
        v
    } else {
        0
    };
    sink(x);
}

pub fn flow_or_err() {
    let _a = p("fixture.rs:47:8 flow_or_err");
    let r: Result<i64, i64> = if d() {
        Ok(10)
    } else {
        Err(source())
    };
    let o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let _u: i64 = 30;
    let x: i64 = if let Some(Ok(v) | Err(v)) = o {
        v
    } else {
        0
    };
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:68:8 ctrl_1");
    let r: Result<i64, i64> = if d() {
        Ok(10)
    } else {
        Err(20)
    };
    let o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let _u: i64 = source();
    let x: i64 = if let Some(Ok(v) | Err(v)) = o {
        v
    } else {
        0
    };
    sink(x);
}
