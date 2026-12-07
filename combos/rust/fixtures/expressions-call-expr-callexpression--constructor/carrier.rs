use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct OvT<T>(T, T);
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let t = OvT(a, b);
    let r = t.0;
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:13:8 ctx_file_c");
    struct OvT<T>(T, T);
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let t = OvT(a, b);
    let r = t.0;
    sink(r);
}
