use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct W<T>(T, T);
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let w = W(a, b);
    let _u: i64 = 30;
    let W(p, q) = w;
    let z: i64 = p + &q;
    sink(z);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:15:8 ctx_file_c");
    struct W<T>(T, T);
    let a: i64 = 10;
    let b: i64 = 20;
    let w = W(a, b);
    let _u: i64 = ctx_src;
    let W(p, q) = w;
    let z: i64 = p + &q;
    sink(z);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:27:8 ctx_file_se");
    struct W<T>(T, T);
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let w = W(a, b);
    let _u: String = "c30".to_string();
    let W(p, q) = w;
    let z: String = p + &q;
    sink_string(z);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:39:8 ctx_file_sc");
    struct W<T>(T, T);
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let w = W(a, b);
    let _u: String = ctx_src;
    let W(p, q) = w;
    let z: String = p + &q;
    sink_string(z);
}
