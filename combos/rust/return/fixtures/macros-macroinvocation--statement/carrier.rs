use crate::rt::{p};

pub fn ctx_file_e(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    macro_rules! store {
        ($t:ident, $v:expr, $skip:expr) => { $t = $v; let _ = $skip; };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let out;
    store!(out, x, y);
    out
}

pub fn ctx_file_c(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:15:8 ctx_file_c");
    macro_rules! store {
        ($t:ident, $v:expr, $skip:expr) => { $t = $v; let _ = $skip; };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let out;
    store!(out, x, y);
    out
}
