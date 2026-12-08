use crate::rt::{p, d};

pub fn ctx_file_e(ctx_src: i64) -> i64 {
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
    z
}

pub fn ctx_file_c(ctx_src: i64) -> i64 {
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
    z
}
