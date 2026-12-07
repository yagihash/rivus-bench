use crate::rt::{p, sink};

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
