use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // The loop goes on while one of the alternatives matches; it ends at the 3, which matches none.
    let mut v = vec![3, 1, 2];
    while let Some(1 | 2) = v.pop() {
        t(2);
        if d() {
            t(3);
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_or_ok() {
    let _a = p("fixture.rs:21:8 flow_or_ok");
    let r: Result<i64, i64> = if d() {
        Ok(source())
    } else {
        Err(20)
    };
    let mut o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(Ok(v) | Err(v)) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_or_err() {
    let _a = p("fixture.rs:42:8 flow_or_err");
    let r: Result<i64, i64> = if d() {
        Ok(10)
    } else {
        Err(source())
    };
    let mut o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(Ok(v) | Err(v)) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn flow_or_skip() {
    let _a = p("fixture.rs:63:8 flow_or_skip");
    let r: Result<i64, i64> = if d() {
        Ok(10)
    } else {
        Err(20)
    };
    let mut o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let mut x: i64 = source();
    let _u: i64 = 40;
    while let Some(Ok(v) | Err(v)) = o {
        x = v;
        o = None;
    }
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:84:8 ctrl_1");
    let r: Result<i64, i64> = if d() {
        Ok(10)
    } else {
        Err(20)
    };
    let mut o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = source();
    while let Some(Ok(v) | Err(v)) = o {
        x = v;
        o = None;
    }
    sink(x);
}
