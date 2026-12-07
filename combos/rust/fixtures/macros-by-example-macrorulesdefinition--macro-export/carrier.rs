use crate::rt::{p, sink};

#[macro_export]
macro_rules! flow_macro_export_arg_file_exp {
    ($e:expr) => { $e };
}

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:8:8 ctx_file_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_file_exp!(y);
    let r = crate::flow_macro_export_arg_file_exp!(x);
    sink(r);
}

#[macro_export]
macro_rules! ctrl_1_file_exp {
    ($e:expr) => { $e };
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:22:8 ctx_file_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_file_exp!(y);
    let r = crate::ctrl_1_file_exp!(x);
    sink(r);
}
