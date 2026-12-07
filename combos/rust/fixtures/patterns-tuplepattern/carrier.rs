use crate::rt::{p, sink};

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
