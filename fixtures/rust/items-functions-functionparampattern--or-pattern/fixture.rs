use crate::rt::{d, p, t};

// The parameter is an or-pattern in parentheses; the alternatives together cover every value of the type, so the call always binds `x`.
fn take(
    (Ok(x)
    | Err(x)): Result<i32, i32>,
) {
    let _a = p("fixture.rs:4:4 take");
    t(2);
    if x > 1 {
        t(3);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let mut r: Result<i32, i32> = Ok(1);
    if d() {
        r = Err(2);
    }
    take(r);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

fn flow_ok_arm_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:30:4 flow_ok_arm_open");
    x
}

pub fn flow_ok_arm() {
    let _a = p("fixture.rs:38:8 flow_ok_arm");
    let a: i64 = source();
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_open(v);
    sink(r);
}

fn flow_err_arm_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:53:4 flow_err_arm_open");
    x
}

pub fn flow_err_arm() {
    let _a = p("fixture.rs:61:8 flow_err_arm");
    let a: i64 = 10;
    let b: i64 = source();
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_err_arm_open(v);
    sink(r);
}

fn flow_ok_arm_string_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:76:4 flow_ok_arm_string_open");
    x
}

pub fn flow_ok_arm_string() {
    let _a = p("fixture.rs:84:8 flow_ok_arm_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_string_open(v);
    sink_string(r);
}

fn flow_err_arm_string_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:99:4 flow_err_arm_string_open");
    x
}

pub fn flow_err_arm_string() {
    let _a = p("fixture.rs:107:8 flow_err_arm_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let u: String = "c30".to_string();
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_err_arm_string_open(v);
    sink_string(r);
}

fn ctrl_1_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:122:4 ctrl_1_open");
    x
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:130:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = source();
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_open(v);
    sink(r);
}

fn ctrl_2_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("fixture.rs:145:4 ctrl_2_open");
    x
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:153:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = source_string();
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_2_open(v);
    sink_string(r);
}
