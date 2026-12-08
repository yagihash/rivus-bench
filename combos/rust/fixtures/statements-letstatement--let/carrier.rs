use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let x: i64 = ctx_src;
    let y = x;
    let x: i64 = 20;
    let _u: i64 = 30;
    let z = if d() {
        y
    } else {
        x
    };
    sink(z);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:17:8 ctx_file_c");
    let x: i64 = 10;
    let y = x;
    let x: i64 = 20;
    let _u: i64 = ctx_src;
    let z = if d() {
        y
    } else {
        x
    };
    sink(z);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:31:8 ctx_file_se");
    let x: String = ctx_src;
    let y = x;
    let x: String = "c20".to_string();
    let _u: String = "c30".to_string();
    let z = if d() {
        y
    } else {
        x
    };
    sink_string(z);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:45:8 ctx_file_sc");
    let x: String = "c10".to_string();
    let y = x;
    let x: String = "c20".to_string();
    let _u: String = ctx_src;
    let z = if d() {
        y
    } else {
        x
    };
    sink_string(z);
}
