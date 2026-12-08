use crate::rt::{p, sink, sink_string};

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

#[macro_export]
macro_rules! flow_macro_export_arg_string_file_exp {
    ($e:expr) => { $e };
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:36:8 ctx_file_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let other = crate::flow_macro_export_arg_string_file_exp!(y);
    let r = crate::flow_macro_export_arg_string_file_exp!(x);
    sink_string(r);
}

#[macro_export]
macro_rules! ctrl_2_file_exp {
    ($e:expr) => { $e };
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:50:8 ctx_file_sc");
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let other = crate::ctrl_2_file_exp!(y);
    let r = crate::ctrl_2_file_exp!(x);
    sink_string(r);
}
