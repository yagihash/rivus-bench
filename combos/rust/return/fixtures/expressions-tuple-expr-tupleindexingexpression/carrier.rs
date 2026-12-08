use crate::rt::{p, d};

pub fn ctx_file_e(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let mut t = (a, b);
    t.1 = c;
    if crate::rt::d() { t.0 } else { t.1 }
}

pub fn ctx_file_c(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:13:8 ctx_file_c");
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let c: i64 = 30;
    let mut t = (a, b);
    t.1 = c;
    if crate::rt::d() { t.0 } else { t.1 }
}
