use crate::rt::{p, d, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("carrier.rs:12:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("carrier.rs:16:30 closure");
        20
    });
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:23:8 ctx_file_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("carrier.rs:32:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("carrier.rs:36:30 closure");
        20
    });
    sink(r);
}
