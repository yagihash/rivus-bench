use crate::rt::{p, sink, sink_string};

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_file_id(a: i64) -> i64 { a }

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:6:8 ctx_file_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_file_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_file_id(a: i64) -> i64 { a }

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:17:8 ctx_file_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_file_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_string_file_id(a: String) -> String { a }

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:28:8 ctx_file_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_file_id(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_2_file_id(a: String) -> String { a }

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:39:8 ctx_file_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_file_id(a) };
    sink_string(r);
}
