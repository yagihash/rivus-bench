use crate::rt::{p};

pub fn ctx_file_e(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let _k = 20;
    let b: i64 = ctx_src;
    let r = ..=b;
    r.end
}

pub fn ctx_file_c(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:11:8 ctx_file_c");
    let _k = ctx_src;
    let b: i64 = 10;
    let r = ..=b;
    r.end
}
