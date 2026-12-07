use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let arr: [i64; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: i64 = first + &last;
    sink(z);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:14:8 ctx_file_c");
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let c: i64 = 30;
    let arr: [i64; 3] = [a, b, c];
    let [first, .., last] = arr;
    let z: i64 = first + &last;
    sink(z);
}
