use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct S<T> {
        a: T,
        b: T,
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let s = S { a, b };
    let _u: i64 = 30;
    let S { a, b: r } = s;
    let z: i64 = a + &r;
    sink(z);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:18:8 ctx_file_c");
    struct S<T> {
        a: T,
        b: T,
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let s = S { a, b };
    let _u: i64 = ctx_src;
    let S { a, b: r } = s;
    let z: i64 = a + &r;
    sink(z);
}
