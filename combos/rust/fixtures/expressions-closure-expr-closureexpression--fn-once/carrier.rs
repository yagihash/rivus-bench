use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let s = Box::new(a);
    let eat = || {
        let _a = p("carrier.rs:8:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:17:8 ctx_file_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let s = Box::new(a);
    let eat = || {
        let _a = p("carrier.rs:22:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink(r);
}
