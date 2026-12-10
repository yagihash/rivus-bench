use crate::rt::{p};

pub fn ctx_file_e(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("carrier.rs:6:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    ctx_res
}

pub fn ctx_file_c(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:21:8 ctx_file_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("carrier.rs:24:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    ctx_res
}
