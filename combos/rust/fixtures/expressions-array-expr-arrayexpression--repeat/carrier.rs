use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let _k = 20;
    let x: i64 = ctx_src;
    let a = [&x; 3];
    let r = a[2].clone();
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:12:8 ctx_file_c");
    let _k = ctx_src;
    let x: i64 = 10;
    let a = [&x; 3];
    let r = a[2].clone();
    sink(r);
}
