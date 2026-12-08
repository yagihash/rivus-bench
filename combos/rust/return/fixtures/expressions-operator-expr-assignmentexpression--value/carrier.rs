use crate::rt::{p};

pub fn ctx_file_e(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let mut x: i64 = 10;
    let w = x;
    x = ctx_src;
    x
}

pub fn ctx_file_c(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:11:8 ctx_file_c");
    let mut x: i64 = ctx_src;
    let w = x;
    x = 20;
    x
}
