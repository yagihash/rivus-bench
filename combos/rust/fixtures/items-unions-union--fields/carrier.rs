use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: ctx_src };
    let u: i64 = 20;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:16:8 ctx_file_c");
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: 10 };
    let u: i64 = ctx_src;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}
