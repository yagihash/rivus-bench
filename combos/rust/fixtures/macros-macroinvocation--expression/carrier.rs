use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    macro_rules! add {
        ($a:expr, $b:expr, $skip:expr) => { $a + &$b };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let u: i64 = 30;
    let r = add!(x, y, u);
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:15:8 ctx_file_c");
    macro_rules! add {
        ($a:expr, $b:expr, $skip:expr) => { $a + &$b };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let u: i64 = ctx_src;
    let r = add!(x, y, u);
    sink(r);
}
