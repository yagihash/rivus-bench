use crate::rt::{p, d, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let r: Result<i64, i64> = if d() {
        Ok(ctx_src)
    } else {
        Err(20)
    };
    let o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let _u: i64 = 30;
    let x: i64 = if let Some(Ok(v) | Err(v)) = o {
        v
    } else {
        0
    };
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:24:8 ctx_file_c");
    let r: Result<i64, i64> = if d() {
        Ok(10)
    } else {
        Err(20)
    };
    let o: Option<Result<i64, i64>> = if d() {
        Some(r)
    } else {
        None
    };
    let _u: i64 = ctx_src;
    let x: i64 = if let Some(Ok(v) | Err(v)) = o {
        v
    } else {
        0
    };
    sink(x);
}
