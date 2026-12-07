use crate::rt::{p, d, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:20:8 ctx_file_i");
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:37:8 ctx_file_c");
    let a: i64 = 10;
    let o: Option<i64> = if d() || 30 < 0 {
        None
    } else {
        Some(a)
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        let Some(v) = o else { break 'b; };
        x = v;
    }
    sink(x);
}
