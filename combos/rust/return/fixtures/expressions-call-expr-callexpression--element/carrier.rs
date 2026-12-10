use crate::rt::{p};

pub fn ctx_file_e(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("carrier.rs:5:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    r
}

pub fn ctx_file_c(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:16:8 ctx_file_c");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("carrier.rs:18:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    r
}
