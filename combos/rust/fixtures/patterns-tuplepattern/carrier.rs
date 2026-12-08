use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let t: (i64, i64) = (a, b);
    let _u: i64 = 30;
    let (p, q) = t;
    let z: i64 = p + &q;
    sink(z);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:14:8 ctx_file_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let t: (i64, i64) = (a, b);
    let _u: i64 = ctx_src;
    let (p, q) = t;
    let z: i64 = p + &q;
    sink(z);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:25:8 ctx_file_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let t: (String, String) = (a, b);
    let _u: String = "c30".to_string();
    let (p, q) = t;
    let z: String = p + &q;
    sink_string(z);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:36:8 ctx_file_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let t: (String, String) = (a, b);
    let _u: String = ctx_src;
    let (p, q) = t;
    let z: String = p + &q;
    sink_string(z);
}
