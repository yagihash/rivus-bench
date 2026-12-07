use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let arr: [i64; 2] = [ctx_src, 20];
    let mut x: i64 = 30;
    let _u: i64 = 40;
    for v in arr {
        x += &v;
    }
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:14:8 ctx_file_c");
    let arr: [i64; 2] = [10, 20];
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    for v in arr {
        x += &v;
    }
    sink(x);
}
