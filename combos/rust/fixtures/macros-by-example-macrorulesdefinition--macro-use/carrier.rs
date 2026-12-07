use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    #[macro_use]
    mod defs {
        macro_rules! from_module {
            ($e:expr) => { $e };
        }
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = from_module!(y);
    let r = from_module!(x);
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:18:8 ctx_file_c");
    #[macro_use]
    mod defs {
        macro_rules! from_module {
            ($e:expr) => { $e };
        }
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = from_module!(y);
    let r = from_module!(x);
    sink(r);
}
