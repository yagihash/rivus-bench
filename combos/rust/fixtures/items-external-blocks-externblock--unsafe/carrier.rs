use crate::rt::{p, sink};

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_file_id")]
extern "C"
fn flow_arg_file_id(x: i64) -> i64 {
    let _a = p("carrier.rs:6:4 flow_arg_file_id");
    x
}

mod flow_arg_file_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_file_id(x: i64) -> i64;
    }
}

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:18:8 ctx_file_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_file_ffi::flow_arg_file_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_file_id")]
extern "C"
fn ctrl_1_file_id(x: i64) -> i64 {
    let _a = p("carrier.rs:29:4 ctrl_1_file_id");
    x
}

mod ctrl_1_file_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_file_id(x: i64) -> i64;
    }
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:41:8 ctx_file_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_file_ffi::ctrl_1_file_id(a) };
    sink(r);
}
