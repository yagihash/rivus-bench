use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = 30;
    let z: i64 = y.clone() + x;
    sink(z);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:16:8 ctx_file_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = ctx_src;
    let z: i64 = y.clone() + x;
    sink(z);
}
