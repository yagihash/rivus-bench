use crate::rt::{p, sink, sink_string};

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

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:33:8 ctx_file_se");
    struct S<T> {
        a: T,
        b: T,
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let s = S { a, b };
    let _u: String = "c30".to_string();
    let S { a, b: r } = s;
    let z: String = a + &r;
    sink_string(z);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:48:8 ctx_file_sc");
    struct S<T> {
        a: T,
        b: T,
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let s = S { a, b };
    let _u: String = ctx_src;
    let S { a, b: r } = s;
    let z: String = a + &r;
    sink_string(z);
}
