use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = 40;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:18:8 ctx_file_c");
    macro_rules! sum {
        ($n:expr) => { $n };
        ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let z: i64 = 30;
    let u: i64 = ctx_src;
    let other = sum!(u);
    let r = sum!(x, y, z);
    sink(r);
}
