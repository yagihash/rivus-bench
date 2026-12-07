use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    static mut FL_S: i64 = 0;
    let a: i64 = ctx_src;
    let u: i64 = 20;
    unsafe {
        FL_S = a;
    }
    let p = std::ptr::addr_of!(FL_S);
    let r = unsafe { (*p).clone() };
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:16:8 ctx_file_c");
    static mut FL_S: i64 = 0;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    unsafe {
        FL_S = a;
    }
    let p = std::ptr::addr_of!(FL_S);
    let r = unsafe { (*p).clone() };
    sink(r);
}
