use crate::rt::{p, sink};

fn flow_elem_file_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("carrier.rs:3:4 flow_elem_file_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:9:8 ctx_file_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_file_first(arr);
    sink(r);
}

fn ctrl_1_file_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("carrier.rs:18:4 ctrl_1_file_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:24:8 ctx_file_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_file_first(arr);
    sink(r);
}
