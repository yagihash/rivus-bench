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

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_or_ok() {
    let _a = p("fixture.rs:25:8 flow_or_ok");
    let a: i64 = source();
    let b: i64 = 20;
    let r: Result<i64, i64> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let _u: i64 = 30;
    let (
        Ok(x)
        | Err(x)
    ) = r;
    sink(x);
}

pub fn flow_or_err() {
    let _a = p("fixture.rs:42:8 flow_or_err");
    let a: i64 = 10;
    let b: i64 = source();
    let r: Result<i64, i64> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let _u: i64 = 30;
    let (
        Ok(x)
        | Err(x)
    ) = r;
    sink(x);
}

pub fn flow_or_ok_string() {
    let _a = p("fixture.rs:59:8 flow_or_ok_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let r: Result<String, String> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let _u: String = "c30".to_string();
    let (
        Ok(x)
        | Err(x)
    ) = r;
    sink_string(x);
}

pub fn flow_or_err_string() {
    let _a = p("fixture.rs:76:8 flow_or_err_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let r: Result<String, String> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let _u: String = "c30".to_string();
    let (
        Ok(x)
        | Err(x)
    ) = r;
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:93:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let r: Result<i64, i64> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let _u: i64 = source();
    let (
        Ok(x)
        | Err(x)
    ) = r;
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:110:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let r: Result<String, String> = if d() {
        Ok(a)
    } else {
        Err(b)
    };
    let _u: String = source_string();
    let (
        Ok(x)
        | Err(x)
    ) = r;
    sink_string(x);
}
