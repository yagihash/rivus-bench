use crate::rt::{p, d, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let g: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) if let Some(w) = &g => v + w,
        Some(v) => v,
        None => 30,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:26:8 ctx_file_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let g: Option<i64> = if d() {
        Some(b)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) if let Some(w) = &g => v + w,
        Some(v) => v,
        None => 30,
    };
    let _u: i64 = ctx_src;
    sink(x);
}
