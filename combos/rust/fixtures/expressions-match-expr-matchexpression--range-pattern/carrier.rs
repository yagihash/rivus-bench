use crate::rt::{p, d, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: i64 = match c {
        0..=2 => ctx_src,
        _ => 20,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:18:8 ctx_file_c");
    let c: i64 = if d() {
        1
    } else {
        5
    };
    let x: i64 = match c {
        0..=2 => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}
