use crate::rt::{p, sink, sink_string};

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

fn flow_elem_string_file_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("carrier.rs:33:4 flow_elem_string_file_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:39:8 ctx_file_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let arr: [String; 2] = [a, u];
    let r = flow_elem_string_file_first(arr);
    sink_string(r);
}

fn ctrl_2_file_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("carrier.rs:48:4 ctrl_2_file_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:54:8 ctx_file_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let arr: [String; 2] = [a, u];
    let r = ctrl_2_file_first(arr);
    sink_string(r);
}
