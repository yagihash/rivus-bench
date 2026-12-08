use crate::rt::{p, d, sink, sink_string};

fn flow_ok_arm_file_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("carrier.rs:3:4 flow_ok_arm_file_open");
    x
}

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:11:8 ctx_file_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_file_open(v);
    sink(r);
}

fn ctrl_1_file_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("carrier.rs:26:4 ctrl_1_file_open");
    x
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:34:8 ctx_file_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_file_open(v);
    sink(r);
}

fn flow_ok_arm_string_file_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("carrier.rs:49:4 flow_ok_arm_string_file_open");
    x
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:57:8 ctx_file_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_string_file_open(v);
    sink_string(r);
}

fn ctrl_2_file_open(
    (Ok(x)
    | Err(x)): Result<String, String>,
) -> String {
    let _a = p("carrier.rs:72:4 ctrl_2_file_open");
    x
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:80:8 ctx_file_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let v: Result<String, String>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_2_file_open(v);
    sink_string(r);
}
