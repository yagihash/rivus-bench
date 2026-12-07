use crate::rt::{p, d, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:15:8 ctx_file_c");
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}
