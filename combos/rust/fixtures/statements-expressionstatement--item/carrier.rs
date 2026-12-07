use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    fn inner(v: i64, w: i64) -> i64 {
        let _a = p("carrier.rs:5:8 inner");
        let _w = w;
        v
    }
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = inner(a, u);
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:16:8 ctx_file_c");
    fn inner(v: i64, w: i64) -> i64 {
        let _a = p("carrier.rs:18:8 inner");
        let _w = w;
        v
    }
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = inner(a, u);
    sink(r);
}
