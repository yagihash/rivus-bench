use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let x: i64 = ctx_src;
    let _k = 20;
    let r = &x;
    sink(r.clone());
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:11:8 ctx_file_c");
    let x: i64 = 10;
    let _k = ctx_src;
    let r = &x;
    sink(r.clone());
}
